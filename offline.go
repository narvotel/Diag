package main

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"designsoft.dev/sdk/packaging"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

//go:embed portable/session.py
var sessionCode []byte

//go:embed portable/flow.py
var entryCode []byte

func (h *Host) codePackage(id string) (FileSet, error) {
	tr, e := get[Trace](h.path("runs", id))
	if e != nil {
		return nil, e
	}
	if tr.Mode == "manual" {
		return nil, errors.New("手动实例没有冻结业务代码")
	}
	f, e := get[Flow](h.path("flows", tr.Flow))
	if e != nil {
		return nil, e
	}
	r, e := f.find(tr.Release)
	if e != nil || tr.Digest != r.Digest {
		return nil, errors.New("实例修订不匹配")
	}
	if e = h.checkPins(r.Probe.Pins); e != nil {
		return nil, e
	}
	calls, e := h.bindings(r.Process)
	if e != nil {
		return nil, e
	}
	targets := obj{}
	for _, binding := range calls {
		src, e := h.permission(binding.Call)
		if e != nil {
			return nil, e
		}
		if !h.exportable[src.Name] {
			return nil, fmt.Errorf("未授权导出 %s 源码", src.Name)
		}
		targets[src.Name] = obj{"folder": "modules/" + scope(src.Name)}
	}
	out := FileSet{"flow.py": entryCode, "runtime/session.py": sessionCode, "runtime/bridge.py": []byte(bridge), "runtime/__init__.py": []byte("# Diag runtime")}
	flow := document(r.Process)
	for _, n := range flow["nodes"].([]obj) {
		if slots := dict(n["slots"]); len(slots) > 0 {
			resolved, e := h.resolvedSlots(slots)
			if e != nil {
				return nil, e
			}
			n["slots"] = resolved
		}
	}

	if r.Probe.Signature != "" {
		src, e := get[FileSet](h.path("modules", r.ID))
		if e != nil {
			return nil, errors.New("未找到本次运行的冻结源码")
		}
		for name, b := range src {
			ext := strings.ToLower(filepath.Ext(name))
			if (ext != ".py" && ext != ".txt" && ext != ".csv" && ext != ".json" && ext != ".toml") || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
				return nil, errors.New("仅允许 UTF-8 业务源码与文本依赖")
			}
			out["modules/"+name] = b
		}
		for _, binding := range calls {
			project := text(binding.Call["project"])
			mod := moduleFile(text(binding.Call["module"]))
			if _, ok := out["modules/"+scope(project)+"/"+mod]; !ok {
				if _, ok = out["modules/"+mod]; !ok {
					return nil, errors.New("缺少冻结模块")
				}
				targets[project] = obj{"folder": "modules"}
			}
		}

	}
	out["configuration.json"] = bytesOf(obj{"flow": flow, "digest": tr.Digest, "release": tr.Release, "inputs": tr.Inputs, "targets": targets})
	assets, e := refs(r.Process)
	if e != nil {
		return nil, e
	}
	for _, v := range tr.Inputs {
		if digestID.MatchString(text(dict(v)["hash"])) {
			assets[text(dict(v)["hash"])] = text(dict(v)["name"])
		}
	}
	for k, name := range assets {
		b, e := h.asset(k)
		if e != nil {
			return nil, e
		}
		if strings.EqualFold(filepath.Ext(name), ".exe") || bytes.HasPrefix(b, []byte("MZ")) || bytes.HasPrefix(b, []byte{127, 'E', 'L', 'F'}) || bytes.HasPrefix(b, []byte("PK")) {
			return nil, errors.New("附件含可执行文件或归档")
		}
		out["uploads/"+k] = b
	}
	return out, nil
}

// SDK 成品通道禁止源文件。签发覆盖全部源码的摘要清单，再将完整 ZIP 登记到私有产品源码通道。
func (h *Host) distribute(id string, files FileSet) ([]byte, error) {
	dir, e := os.MkdirTemp(h.dir, "package-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	sums := map[string]string{}
	for name, b := range files {
		sums[name] = hash(b)
	}
	files["checksums.txt"] = bytesOf(sums)
	files["README.txt"] = []byte("Python 3.10+ and target dependencies. Run python flow.py --mode serial or python flow.py --mode parallel --max-parallel 2. Type back VISIT_ID PORT REASON to restore a visit. Verify the archive digest with the publisher before use.")
	recipe := packaging.Recipe{Product: "Diag", Version: "2", Source: id, Platform: "python", SDK: "0.1.0-rc.5", Schema: "diag-2"}
	for _, name := range []string{"checksums.txt", "README.txt"} {
		if e = os.WriteFile(filepath.Join(dir, name), files[name], 0600); e != nil {
			return nil, e
		}
		recipe.Files = append(recipe.Files, packaging.File{Path: name, Kind: "notice"})
	}
	pub, priv, e := h.signer()
	if e != nil {
		return nil, e
	}
	var buf bytes.Buffer
	if e = packaging.Package(dir, recipe, priv, &buf); e != nil {
		return nil, e
	}
	path := filepath.Join(dir, "control.zip")
	if e = os.WriteFile(path, buf.Bytes(), 0600); e != nil {
		return nil, e
	}
	if _, e = packaging.Verify(path, pub); e != nil {
		return nil, e
	}
	z, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		return nil, e
	}
	for _, f := range z.File {
		reader, err := f.Open()
		if err != nil {
			return nil, err
		}
		files[f.Name], err = io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return nil, err
		}
	}
	body, e := archive(files)
	if e != nil {
		return nil, e
	}
	channel := packaging.NewChannel(pub)
	d, e := channel.RegisterPrivate(id, packaging.ProductSource, body)
	if e != nil {
		return nil, e
	}
	if e = channel.SetGrant("authorized-local-export", packaging.ProductSource, true); e != nil {
		return nil, e
	}
	result, e := channel.Fetch("authorized-local-export", d.ID)
	if e != nil {
		return nil, e
	}
	if hash(result) != d.SHA256 {
		return nil, errors.New("归档摘要不匹配")
	}
	return result, nil
}
func (h *Host) signer() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	defer h.hold("signer")()
	key := h.path("settings", "signing")
	priv, e := get[ed25519.PrivateKey](key)
	if errors.Is(e, missing) {
		_, priv, e = ed25519.GenerateKey(nil)
		if e == nil {
			e = key.put(priv)
		}
	}
	if e != nil {
		return nil, nil, e
	}
	if len(priv) != ed25519.PrivateKeySize {
		return nil, nil, errors.New("签发密钥无效")
	}
	return priv.Public().(ed25519.PublicKey), priv, nil
}
