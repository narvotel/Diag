package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"designsoft.dev/sdk/catalog"
	sc "designsoft.dev/sdk/studiocatalog"
)

type Wrapper struct {
	SlotRole    string           `json:"slotRole,omitempty"`
	DefaultView string           `json:"defaultView,omitempty"`
	ID          string           `json:"id"`
	Version     string           `json:"version"`
	Name        string           `json:"name"`
	Module      string           `json:"module"`
	Spec        sc.InterfaceSpec `json:"spec"`
	Sample      obj              `json:"sample"`
	Constructor obj              `json:"constructor"`
	Expected    obj              `json:"expected"`
	Signature   string           `json:"signatureFingerprint"`
	Content     string           `json:"content"`
	Lock        catalog.EnvLock  `json:"lock"`
	Draft       string           `json:"draftId"`
	Generation  int64            `json:"generation"`
	Stage       string           `json:"stage"`
}
type library struct {
	Snapshot []byte
	Items    map[string]Wrapper
}

func (h *Host) library(id string) (library, error) {
	l, e := get[library](h.path("managed", id))
	if errors.Is(e, missing) {
		return library{Items: map[string]Wrapper{}}, nil
	}
	return l, e
}

type directoryInterface struct {
	sc.PublicInterface
	Project     string `json:"project"`
	SlotRole    string `json:"slotRole"`
	DefaultView string `json:"defaultView,omitempty"`
}

func (w *Wrapper) validateRole() error {
	if w.Spec.Kind == catalog.Constructor && w.SlotRole != "" && w.SlotRole != "constructs" {
		return errors.New("构造器仅可挂载到开始节点的构造槽")
	}
	if w.Spec.Kind != catalog.Constructor && !slices.Contains([]string{"", "fetch", "process", "present", "decide"}, w.SlotRole) {
		return errors.New("无效的默认诊断槽位")
	}
	if w.SlotRole == "present" {
		if w.DefaultView == "" {
			w.DefaultView = "metrics"
		}
		if !slices.Contains([]string{"metrics", "table", "line", "text", "image"}, w.DefaultView) {
			return errors.New("无效的默认展示类型")
		}
	} else if w.DefaultView != "" {
		return errors.New("只有展示槽允许指定展示类型")
	}
	return nil
}

func (w Wrapper) role() string {
	if w.Spec.Kind == catalog.Constructor {
		return "constructs"
	}
	if w.SlotRole != "" {
		return w.SlotRole
	}
	judgments := 0
	for _, p := range w.Spec.PublicOutputs {
		if p.Key == "result" {
			return "decide"
		}
		if p.Schema.Type == "judgment" {
			judgments++
		}
	}
	if judgments == 1 {
		return "decide"
	}
	return "fetch"
}

func (h *Host) published(id string, palette bool) ([]directoryInterface, error) {
	for _, b := range h.businesses() {
		if b.ID == id {
			l, e := h.library(id)
			if e != nil {
				return nil, e
			}
			result := []directoryInterface{}
			if len(l.Snapshot) == 0 {
				return result, nil
			}
			dir, e := os.MkdirTemp(h.dir, "catalog-")
			if e != nil {
				return nil, e
			}
			defer os.RemoveAll(dir)
			path := filepath.Join(dir, "workflow.json")
			if e = os.WriteFile(path, l.Snapshot, 0600); e != nil {
				return nil, e
			}
			p, env := b.sdk()
			host, e := sc.Open(sc.Config{Project: p, Environment: env}, path)
			if e != nil {
				return nil, e
			}
			views, e := host.PublicInterfaces(actor("diag-slot", catalog.UseNode))
			if e != nil {
				return nil, e
			}
			for _, v := range views {
				if w, ok := l.Items[v.ID+"@"+v.Version]; ok && w.Stage == "published" && w.current(b) == nil {
					if palette {
						for i, port := range v.Inputs {
							for _, p := range w.Spec.PublicInputs {
								if p.Key == port.Key && publicDefault(p.Key, p.Value) {
									v.Inputs[i].Value = p.Value
								}
							}
						}
					}
					result = append(result, directoryInterface{v, b.Name, w.role(), w.DefaultView})
				}
			}
			return result, nil
		}
	}
	return nil, missing
}
func (w Wrapper) current(b Business) error {
	p, env := b.sdk()
	if e := catalog.VerifyLock(w.Lock, p, env); e != nil {
		return e
	}
	src, e := b.module(w.Module)
	if e != nil {
		return e
	}
	if !slices.Contains(src.Exports, w.Spec.Symbol) {
		return catalog.ErrDenied
	}
	return nil
}
func (w Wrapper) call(b Business, args obj) obj {
	s := w.Spec
	return obj{"project": b.Name, "module": w.Module, "interface": s.Symbol, "arguments": args, "object": s.ObjectOutput + s.ObjectBinding, "_contract": cast[obj](s), "_version": w.ID + "@" + w.Version, "_content": w.Content}
}
func (h *Host) resolve(c obj) (obj, error) {
	if c == nil || len(c) == 0 {
		return c, nil
	}
	for k := range c {
		if strings.HasPrefix(k, "_") {
			return nil, catalog.ErrDenied
		}
	}
	ref := dict(c["managed"])
	if ref == nil {
		if c["module"] == nil && c["project"] != nil {
			b, e := h.project(text(c["project"]))
			if e != nil {
				return nil, e
			}
			c = merge(cast[obj](c), "module", b.Module)
		}
		return c, nil
	}
	b, e := h.project(text(c["project"]))
	if e != nil {
		return nil, e
	}
	l, e := h.library(b.ID)
	if e != nil {
		return nil, e
	}
	w, ok := l.Items[text(ref["id"])+"@"+text(ref["version"])]
	if !ok || w.Stage != "published" || w.current(b) != nil || c["interface"] != nil || c["human"] != nil {
		return nil, errors.New("受管接口未发布、版本失效或绑定冲突")
	}
	out := w.call(b, dict(c["arguments"]))
	if name := text(c["object"]); name != "" && name != out["object"] {
		return nil, errors.New("受管对象句柄不匹配")
	}
	for _, k := range []string{"view", "useCache"} {
		if v, ok := c[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (h *Host) resolvedSlots(slots obj) (obj, error) {
	out := obj{}
	for key, raw := range slots {
		if key == "constructs" {
			var cs []any
			for _, v := range list(raw) {
				c, e := h.resolve(dict(v))
				if e != nil {
					return nil, e
				}
				cs = append(cs, c)
			}
			out[key] = cs
		} else {
			c, e := h.resolve(dict(raw))
			if e != nil {
				return nil, e
			}
			if len(c) > 0 {
				out[key] = c
			}
		}
	}
	return out, nil
}

// 限定为可在离线端逐项复现的声明式映射。超出部分必须显式拒绝。
func (w *Wrapper) prepare(ctx context.Context, b Business) error {
	s, e := b.module(w.Module)
	if e != nil {
		return e
	}
	w.Module = s.Module
	c, e := b.inspect(ctx, s, w.Spec.Symbol)
	if e != nil {
		return e
	}
	if !c.KeywordSupported || w.Spec.Kind != "" && c.Kind != w.Spec.Kind || w.Signature != "" && w.Signature != c.SignatureFingerprint {
		return catalog.ErrDrift
	}
	w.Spec.Kind = c.Kind
	if e = w.validateRole(); e != nil {
		return e
	}
	w.Signature = c.SignatureFingerprint
	if w.Expected == nil {
		return errors.New("需要公开预期结果，构造器使用空对象")
	}
	if c.Kind == catalog.Constructor && (w.Spec.ObjectOutput == "" || len(w.Spec.Outputs) > 0) || c.Kind == catalog.InstanceMethod && w.Spec.ObjectBinding == "" {
		return errors.New("对象句柄或构造器输出无效")
	}
	for _, m := range []map[string]sc.Mapping{w.Spec.InputMap, w.Spec.OutputMap} {
		for _, v := range m {
			if v.Handler != "" || !slices.Contains([]string{"literal", "source", "omit"}, v.Kind) {
				return errors.New("该映射不能独立交付")
			}
		}
	}
	if e = sc.ValidateInterfaceSpec(w.Spec); e != nil {
		return e
	}
	present := map[string]bool{}
	for _, p := range w.Spec.Inputs {
		if !slices.ContainsFunc(c.Parameters, func(v catalog.Parameter) bool { return p.Key == v.Name }) {
			return fmt.Errorf("未声明的形参 %s", p.Key)
		}
		present[p.Key] = true
	}
	for _, p := range c.Parameters {
		if p.Required && !present[p.Name] {
			return fmt.Errorf("缺少形参 %s", p.Name)
		}
	}
	p, env := b.sdk()
	w.Lock = catalog.Lock(p, env)
	return nil
}
func (h *Host) trial(ctx context.Context, b Business, w Wrapper, values obj) (obj, error) {
	args, e := sc.MapInputs(w.Spec, values, nil)
	if e != nil {
		return nil, e
	}
	call := w.call(b, nil)
	call["arguments"] = literalArgs(args)
	delete(call, "_contract")
	calls := []Binding{{"trial", "test", call}}
	slots := obj{}
	if w.Spec.Kind == catalog.InstanceMethod {
		ctor := obj{"project": b.Name, "module": w.Module, "interface": strings.Split(w.Spec.Symbol, ".")[0], "object": w.Spec.ObjectBinding, "arguments": literalArgs(w.Constructor)}
		calls = append(calls, Binding{"trial", "constructs", ctor})
		slots["constructs"] = []any{ctor}
	}
	if w.Spec.Kind == catalog.Constructor {
		slots["constructs"] = []any{call}
	} else {
		slots["test"] = call
	}
	files, e := h.sourcesFor(calls)
	if e != nil {
		return nil, e
	}
	if hash(bytesOf(files)) != w.Content {
		return nil, catalog.ErrDrift
	}
	result, _, e := h.call(ctx, files, b.ID, "trial", obj{"action": "execute", "slots": slots}, nil)
	if e != nil {
		return nil, e
	}
	raw := dict(result["test"])
	if raw == nil {
		raw = obj{}
		if len(w.Spec.Outputs) == 1 {
			raw[w.Spec.Outputs[0].Key] = result["test"]
		} else if result["test"] != nil {
			return nil, errors.New("试跑返回端口不匹配")
		}
	}
	return sc.MapOutputs(w.Spec, raw, nil)
}
func literalArgs(values obj) obj {
	out := obj{}
	for k, v := range values {
		out[k] = obj{"lit": v}
	}
	return out
}
func reviewer(r *http.Request) bool {
	key := os.Getenv("DIAG_REVIEW_TOKEN")
	return key != "" && key != os.Getenv("DIAG_ADMIN_TOKEN") && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) == 1
}
func (h *Host) manage(r *http.Request, b Business, tail []string, data obj) (any, error) {
	ctx := r.Context()
	lib, e := h.library(b.ID)
	if e != nil {
		return nil, e
	}
	if len(tail) == 1 && tail[0] == "drafts" && r.Method == "GET" {
		return lib.Items, nil
	}
	if r.Method != "POST" {
		return nil, missing
	}
	operation := "draft"
	if len(tail) == 1 {
		operation = tail[0]
	} else if len(tail) > 1 {
		return nil, missing
	}
	key := text(data["id"]) + "@" + text(data["version"])
	w, found := lib.Items[key]
	if operation == "draft" {
		if found && w.Stage != "returned" {
			return nil, catalog.ErrConflict
		}
		gen := w.Generation
		w = Wrapper{}
		if err := json.Unmarshal(bytesOf(data), &w); err != nil {
			return nil, errors.New("无效的接口封装声明")
		}
		w.Stage = "draft"
		w.Generation = gen
		if e = w.prepare(ctx, b); e != nil {
			return nil, e
		}
		files, err := h.sourcesFor([]Binding{{"trial", "test", w.call(b, nil)}})
		if err != nil {
			return nil, err
		}
		w.Content = hash(bytesOf(files))
	} else if !found || w.current(b) != nil {
		return nil, catalog.ErrDrift
	}
	if operation != "draft" && data["generation"] != float64(w.Generation) {
		return nil, catalog.ErrConflict
	}
	project, env := b.sdk()
	invoke := func(ctx context.Context, values obj) (obj, error) { return h.trial(ctx, b, w, values) }
	var actual obj
	cfg := sc.Config{Project: project, Environment: env, Invokers: map[string]sc.InvokeFunc{w.Spec.Symbol: invoke},
		VerifyPublication: func(ctx context.Context, n catalog.Node) error {
			var err error
			actual, err = invoke(ctx, w.Sample)
			if err != nil {
				return err
			}
			if string(bytesOf(w.Expected)) != string(bytesOf(actual)) {
				return errors.New("试跑结果不一致")
			}
			return nil
		}}
	work, e := os.MkdirTemp(h.dir, "catalog-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(work)
	path := filepath.Join(work, "workflow.json")
	host := sc.New(cfg)
	if lib.Snapshot != nil {
		if e = os.WriteFile(path, lib.Snapshot, 0600); e != nil {
			return nil, e
		}
		host, e = sc.Open(cfg, path)
		if e != nil {
			return nil, e
		}
	}
	author := actor("diag-author", catalog.Author)
	send := func(a catalog.Principal, action string, value obj) error {
		receipt := host.Handle(ctx, a, sc.Request{RequestID: uid(), ProjectID: b.ID, RevisionID: project.Revision, ModelSignature: env.DependencyLock, Name: "catalog." + action, Data: bytesOf(value)})
		if receipt.Status != "success" {
			return fmt.Errorf("%s 未通过 %s", action, receipt.Message)
		}
		w.Draft = receipt.DraftID
		w.Generation = receipt.Generation
		return nil
	}
	ref := func() obj { return obj{"draftId": w.Draft, "generation": w.Generation} }
	switch operation {
	case "draft":
		e = send(author, "save-draft", obj{"generation": w.Generation, "name": w.Name, "version": w.Version, "contract": obj{"interfaceId": w.ID, "spec": w.Spec, "verification": obj{"slotRole": w.SlotRole, "defaultView": w.DefaultView, "module": w.Module, "source": w.Content, "signature": w.Signature, "sample": w.Sample, "expected": w.Expected, "constructor": w.Constructor}}})
	case "trial":
		if e = send(actor("diag-verifier", catalog.TestNode), "verify-draft", ref()); e == nil {
			e = send(author, "submit-draft", ref())
		}
		w.Stage = "pending"
	case "review":
		if !reviewer(r) {
			return nil, catalog.ErrDenied
		}
		approve := data["approve"] == true
		e = host.ReviewDraft(actor("diag-reviewer", catalog.ReviewNode), w.Draft, w.Generation, approve, text(data["reason"]))
		if e == nil {
			_, w.Generation, e = host.DraftStatus(author, w.Draft)
		}
		w.Stage = "returned"
		if approve {
			w.Stage = "approved"
		}
	case "publish":
		files, err := h.sourcesFor([]Binding{{"trial", "test", w.call(b, nil)}})
		if err != nil || hash(bytesOf(files)) != w.Content {
			return nil, catalog.ErrDrift
		}
		e = send(actor("diag-publisher", catalog.Publish), "publish-draft", ref())
		w.Stage = "published"
		if e == nil {
			_, e = host.PublicInterfaces(actor("diag-slot", catalog.UseNode))
		}
	default:
		return nil, missing
	}
	if e != nil {
		return nil, e
	}
	if e = host.Persist(path); e != nil {
		return nil, e
	}
	lib.Snapshot, e = os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	lib.Items[key] = w
	return obj{"id": w.ID, "version": w.Version, "stage": w.Stage, "draftId": w.Draft, "generation": w.Generation, "actual": actual, "signatureFingerprint": w.Signature, "content": w.Content}, h.path("managed", b.ID).put(lib)
}
