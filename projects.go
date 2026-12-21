package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"designsoft.dev/sdk/catalog"
)

type Business struct {
	Source
	ID       string              `json:"id"`
	Python   string              `json:"python"`
	Modules  map[string][]string `json:"modules,omitempty"`
	Revision int64               `json:"revision"`
}

func (b Business) sdk() (catalog.Project, catalog.Environment) {
	p := catalog.Project{ID: b.ID, Root: b.Root, Revision: fmt.Sprintf("r%d", b.Revision)}
	return p, catalog.Environment{ID: b.ID, Python: b.Python, WorkDir: b.Root, Revision: b.Revision, DependencyLock: hash(bytesOf(b))}
}
func (b Business) sources() []Source {
	out := []Source{b.Source}
	for m, f := range b.Modules {
		s := b.Source
		s.Module = m
		s.Exports = f
		out = append(out, s)
	}
	return out
}
func (b Business) module(m string) (Source, error) {
	if m == "" {
		m = b.Module
	}
	for _, s := range b.sources() {
		if s.Module == m {
			return s, nil
		}
	}
	return Source{}, errors.New("模块未经授权")
}
func (b *Business) check() error {
	if !validKey(b.Name) || strings.TrimSpace(b.Name) != b.Name || b.Root == "" || b.Python == "" {
		return errors.New("请填写工程名称、目录、模块和解释器")
	}
	if _, ok := b.Modules[b.Module]; ok {
		return errors.New("重复默认模块")
	}
	var err error
	b.Root, err = filepath.Abs(b.Root)
	if err != nil {
		return err
	}
	b.Root, err = filepath.EvalSymlinks(b.Root)
	if err != nil {
		return err
	}
	exe, e := exec.LookPath(b.Python)
	if e != nil {
		return e
	}
	b.Python, e = filepath.Abs(exe)
	if e != nil {
		return e
	}
	if strings.Contains(strings.ToLower(filepath.ToSlash(b.Python)), "/windowsapps/") {
		return errors.New("需指定实际 Python 解释器")
	}
	p, env := b.sdk()
	for _, s := range b.sources() {
		if !validModule(s.Module) || s.Module == "node_sdk" {
			return errors.New("无效模块")
		}
		for _, name := range append([]string{moduleFile(s.Module)}, s.Include...) {
			if !filepath.IsLocal(name) || strings.Contains(name, ":") {
				return errors.New("依赖越界")
			}
			file := filepath.Join(s.Root, name)
			if err := catalog.ValidatePaths(p, env, []string{file}); err != nil {
				return err
			}
			if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
				return errors.New("模块或依赖文件不存在")
			}
		}
		for _, name := range s.Exports {
			for _, part := range strings.Split(name, ".") {
				if !ident.MatchString(part) {
					return errors.New("仅可授权公开接口")
				}
			}
		}
	}
	return nil
}
func (h *Host) setRegistry(projects []Business) error {
	if projects == nil {
		projects = []Business{}
	}
	if e := h.path("projects", "registry").put(projects); e != nil {
		return e
	}
	h.projects = projects
	h.sources = nil
	for _, b := range projects {
		h.sources = append(h.sources, b.sources()...)
	}
	return nil
}
func (h *Host) initialize(sources []Source, preset string) error {
	projects, e := get[[]Business](h.path("projects", "registry"))
	if errors.Is(e, missing) {
		byName := map[string]int{}
		if preset != "" {
			initial, err := read[[]Business](preset)
			if err != nil {
				return err
			}
			for _, b := range initial {
				if !filepath.IsAbs(b.Root) {
					b.Root = filepath.Join(filepath.Dir(preset), b.Root)
				}
				if b.Python == "" {
					b.Python = h.python
				}
				b.ID = uid()
				b.Revision = 1
				if err = b.check(); err != nil {
					return err
				}
				if idx, ok := byName[b.Name]; ok {
					prev := &projects[idx]
					if prev.Root != b.Root || prev.Python != b.Python || prev.Module == b.Module || len(b.Modules) > 0 {
						return errors.New("预置工程声明冲突")
					}
					if _, ok := prev.Modules[b.Module]; ok {
						return errors.New("重复模块")
					}
					prev.Modules[b.Module] = b.Exports
					for _, v := range b.Include {
						if !slices.Contains(prev.Include, v) {
							prev.Include = append(prev.Include, v)
						}
					}
					continue
				}
				if b.Modules == nil {
					b.Modules = map[string][]string{}
				}
				byName[b.Name] = len(projects)
				projects = append(projects, b)
			}
		}
		for _, s := range sources {
			if !validKey(s.Name) || !validModule(s.Module) {
				return errors.New("无效授权模块")
			}
			root, e := filepath.Abs(s.Root)
			if e != nil {
				return e
			}
			s.Root = root
			if i, ok := byName[s.Name]; ok {
				if projects[i].Root != root {
					return errors.New("同一工程具有不同根目录")
				}
				if projects[i].Module == s.Module || projects[i].Modules[s.Module] != nil {
					return errors.New("重复模块")
				}
				projects[i].Modules[s.Module] = s.Exports
				continue
			}
			byName[s.Name] = len(projects)
			projects = append(projects, Business{Source: s, ID: uid(), Python: h.python, Revision: 1, Modules: map[string][]string{}})
		}
	} else if e != nil {
		return e
	}
	return h.setRegistry(projects)
}
func (h *Host) businesses() []Business {
	h.registry.RLock()
	defer h.registry.RUnlock()
	return slices.Clone(h.projects)
}
func (h *Host) authorized() []Source {
	h.registry.RLock()
	defer h.registry.RUnlock()
	return slices.Clone(h.sources)
}
func (h *Host) project(name string) (Business, error) {
	for _, b := range h.businesses() {
		if b.Name == name {
			return b, nil
		}
	}
	return Business{}, missing
}
func actor(id string, grant catalog.Permission) catalog.Principal {
	return catalog.Principal{ID: id, Grants: map[catalog.Permission]bool{grant: true, catalog.ReadRaw: true}}
}
func (b Business) inspect(ctx context.Context, s Source, name string) (catalog.Candidate, error) {
	if !slices.Contains(s.Exports, name) {
		return catalog.Candidate{}, catalog.ErrDenied
	}
	p, env := b.sdk()
	return catalog.InspectTarget(ctx, actor("probe", catalog.Probe), p, env, filepath.Join(b.Root, moduleFile(s.Module)), name)
}
func (b Business) probe(ctx context.Context, m string) ([]obj, error) {
	s, e := b.module(m)
	if e != nil {
		return nil, e
	}
	out := []obj{}
	// 新工程允许管理员先探测再勾选授权，探测不授予槽位调用权。
	if len(s.Exports) == 0 {
		d, err := catalog.DiscoverPython(b.Root)
		if err != nil {
			return nil, err
		}
		for _, c := range d.Candidates {
			if strings.ReplaceAll(c.Module, "/", ".") == s.Module {
				s.Exports = append(s.Exports, c.Name)
			}
		}
	}
	for _, name := range s.Exports {
		c, e := b.inspect(ctx, s, name)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", name, e)
		}
		defaults := obj{}
		required := []string{}
		for _, p := range c.Parameters {
			if p.Required {
				required = append(required, p.Name)
			}
			if p.Default != nil {
				defaults[p.Name] = p.Default
			}
		}
		out = append(out, obj{"name": name, "module": s.Module, "kind": c.Kind, "parameters": append([]catalog.Parameter{}, c.Parameters...), "defaults": defaults, "required": required, "docstring": c.Docstring, "signature": c.Signature, "signatureFingerprint": c.SignatureFingerprint, "fingerprint": c.Fingerprint, "keywordSupported": c.KeywordSupported})
	}
	return out, nil
}
func (h *Host) projectAPI(r *http.Request, parts []string, data obj) (any, error) {
	id := ""
	if len(parts) > 1 {
		id = parts[1]
	}
	if len(parts) == 3 && parts[2] == "interfaces" && r.Method == "GET" {
		return h.published(id, false)
	}
	if !identity(r.Context()).admin && !(len(parts) == 4 && parts[2] == "interfaces" && reviewer(r) && (parts[3] == "review" || parts[3] == "drafts")) {
		return nil, errors.New("工程管理需要 DIAG_ADMIN_TOKEN 授权")
	}
	defer h.hold("projects")()
	all := h.businesses()
	idx := slices.IndexFunc(all, func(p Business) bool { return p.ID == id })
	if id != "" && idx < 0 {
		return nil, missing
	}
	if len(parts) > 2 {
		if idx < 0 {
			return nil, missing
		}
		b := all[idx]
		if parts[2] == "probe" && (r.Method == "GET" || r.Method == "POST") {
			module := r.URL.Query().Get("module")
			if module == "" {
				module = text(data["module"])
			}
			return b.probe(r.Context(), module)
		}
		if parts[2] == "interfaces" {
			return h.manage(r, b, parts[3:], data)
		}
		return nil, missing
	}
	var b Business
	if idx >= 0 {
		b = cast[Business](all[idx])
	}
	switch r.Method {
	case "GET":
		if id == "" {
			return all, nil
		}
		return b, nil
	case "DELETE":
		if idx < 0 {
			return nil, missing
		}
		h.registry.Lock()
		defer h.registry.Unlock()
		return obj{"deleted": id}, h.setRegistry(slices.Delete(all, idx, idx+1))
	case "POST", "PUT", "PATCH":
		if (idx < 0) != (r.Method == "POST") {
			return nil, missing
		}
		id, rev := b.ID, b.Revision
		if e := json.Unmarshal(bytesOf(data), &b); e != nil {
			return nil, e
		}
		if idx < 0 {
			id = uid()
			if b.Python == "" {
				b.Python = h.python
			}
		}
		b.ID = id
		b.Revision = rev + 1
		if e := b.check(); e != nil {
			return nil, e
		}
		for _, other := range all {
			if other.ID != id && strings.EqualFold(b.Name, other.Name) {
				return nil, errors.New("工程名重复")
			}
		}
		if idx < 0 {
			all = append(all, b)
		} else {
			all[idx] = b
		}
		h.registry.Lock()
		defer h.registry.Unlock()
		return b, h.setRegistry(all)
	}
	return nil, missing
}
