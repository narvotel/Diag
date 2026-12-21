package main

import (
	"archive/zip"
	"bytes"
	sdk "designsoft.dev/sdk/studiobridge"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Diag 的公开过程交换格式。转换仅发生在文件边界，编辑和发布仍使用 SDK 原生 Process。
func document(p sdk.Process) obj {
	nodes := []obj{}
	for _, n := range p.Graph.Nodes {
		row := obj{"id": n.ID, "title": n.Title, "kind": n.Kind, "position": n.Position}
		for k, v := range cfg(n) {
			if k != "parked" {
				row[k] = v
			}
		}
		fields := obj{}
		for k, v := range dict(cfg(n)["parked"]) {
			fields[k] = v
		}
		for _, f := range p.Fields[n.ID] {
			if f.Key == "detail" {
				row["detail"] = f.Value
			} else {
				fields[f.Key] = f.Value
			}
		}
		if len(fields) > 0 {
			row["fields"] = fields
		}
		nodes = append(nodes, row)
	}
	edges := []obj{}
	for i, e := range p.Graph.Edges {
		row := obj{"id": e.ID, "from": e.Source, "to": e.Target, "order": i}
		if e.SourcePort != "default" {
			row["branch"] = e.SourcePort
		}
		edges = append(edges, row)
	}
	return obj{"format": 1, "name": p.Graph.Name, "nodes": nodes, "edges": edges}
}
func refs(p sdk.Process) (map[string]string, error) {
	out := map[string]string{}
	for _, n := range p.Graph.Nodes {
		for _, raw := range list(cfg(n)["attachments"]) {
			v := dict(raw)
			k := text(v["hash"])
			if !digestID.MatchString(k) {
				return nil, fmt.Errorf("%s 附件缺少内容摘要", n.Title)
			}
			out[k] = text(v["name"])
		}
	}
	return out, nil
}
func (h *Host) asset(key string) ([]byte, error) {
	if !digestID.MatchString(key) {
		return nil, errors.New("文件摘要格式无效")
	}
	b, e := os.ReadFile(filepath.Join(h.dir, "files", key))
	if e != nil || hash(b) != key {
		return nil, fmt.Errorf("文件不存在或摘要不符 %s", key[:10])
	}
	return b, nil
}
func (h *Host) packageFlow(f Flow) (FileSet, error) {
	data := FileSet{"workflow.json": bytesOf(document(f.Head))}
	items := []obj{}
	refs, e := refs(f.Head)
	if e != nil {
		return nil, e
	}
	for k, name := range refs {
		b, e := h.asset(k)
		if e != nil {
			return nil, e
		}
		file := "attachments/" + k
		data[file] = b
		items = append(items, obj{"file": file, "size": len(b), "name": name, "hash": k})
	}
	data["manifest.json"] = bytesOf(obj{"kind": "olive-flow-package", "format": 1, "version": "committed", "flow": obj{"id": f.ID, "name": f.Head.Graph.Name}, "docFile": "workflow.json", "attachments": items})
	return data, nil
}
func archive(data FileSet) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, b := range data {
		if !fs.ValidPath(name) || strings.ContainsAny(name, ":\\") {
			return nil, errors.New("包内路径不合法")
		}
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}

		w, e := z.CreateHeader(hdr)
		if e != nil {
			return nil, e
		}
		if _, e = w.Write(b); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

const maxPackage = 200 << 20

func (h *Host) importPackage(buf []byte) (Flow, error) {
	var f Flow
	z, e := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if e != nil {
		return f, errors.New("需要有效的流程 ZIP")
	}
	data := FileSet{}
	total := 0
	for _, item := range z.File {
		if item.FileInfo().IsDir() {
			continue
		}
		name := item.Name
		if !fs.ValidPath(name) || strings.ContainsAny(name, ":\\") || !item.Mode().IsRegular() || item.UncompressedSize64 > 64<<20 || len(data) >= 2000 {
			return f, errors.New("包内文件名、类型或容量无效")
		}
		if _, ok := data[name]; ok {
			return f, errors.New("包内存在重名文件")
		}
		total += int(item.UncompressedSize64)
		if total > maxPackage {
			return f, errors.New("解压后超出容量")
		}
		r, e := item.Open()
		if e != nil {
			return f, e
		}
		b, e := io.ReadAll(io.LimitReader(r, int64(item.UncompressedSize64)+1))
		r.Close()
		if e != nil || len(b) != int(item.UncompressedSize64) {
			return f, errors.New("归档校验失败")
		}
		data[name] = b
	}
	var raw, meta obj
	if e = json.Unmarshal(bytes.TrimPrefix(data["workflow.json"], []byte{239, 187, 191}), &raw); e != nil {
		return f, errors.New("workflow.json 不可读")
	}
	if b, ok := data["manifest.json"]; ok {
		if json.Unmarshal(b, &meta) != nil || meta["kind"] != "olive-flow-package" {
			return f, errors.New("流程包清单不匹配")
		}
	}
	p, e := importFlow(raw, uid())
	if e != nil {
		return f, e
	}
	names := map[string]string{}
	for _, item := range list(meta["attachments"]) {
		names[text(dict(item)["hash"])] = text(dict(item)["file"])
	}
	refs, e := refs(p)
	if e != nil {
		return f, e
	}
	for k, original := range refs {
		name := names[k]
		if name == "" {
			name = "attachments/" + original
			names[k] = name
		}
		b, ok := data[name]
		if !ok || !strings.HasPrefix(name, "attachments/") || hash(b) != k {
			return f, errors.New("附件缺失或不匹配 " + original)
		}
	}
	for k := range refs {
		if e = h.putFile(k, data[names[k]]); e != nil {
			return f, e
		}
	}
	return h.newFlow("", raw)
}
func (h *Host) packages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	err := func() error {
		path := strings.TrimPrefix(r.URL.Path, "/api/packages/")
		if r.Method == "POST" && path == "import" {
			b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPackage))
			if e != nil {
				return errors.New("文件超过 200 MiB")
			}
			f, e := h.importPackage(b)
			if e != nil {
				return e
			}
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(f)
		}
		kind, id, ok := strings.Cut(path, "/")
		if !ok || !validKey(id) || !filepath.IsLocal(id) || strings.Contains(id, ":") || r.Method != "GET" {
			return errors.New("无效请求")
		}
		var files FileSet
		var e error
		switch kind {
		case "flow":
			f, err := get[Flow](h.path("flows", id))
			if err != nil {
				return err
			}
			files, e = h.packageFlow(f)
		case "code":
			files, e = h.codePackage(id)
		default:
			return errors.New("未知导出类型")
		}
		if e != nil {
			return e
		}
		var b []byte
		if kind == "code" {
			b, e = h.distribute(id, files)
		} else {
			b, e = archive(files)
		}
		if e != nil {
			return e
		}
		if kind == "code" {
			pub, _, err := h.signer()
			if err != nil {
				return err
			}
			w.Header().Set("X-Diag-Ed25519", fmt.Sprintf("%x", []byte(pub)))
			w.Header().Set("X-Diag-SHA256", hash(b))
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=diag-"+kind+".zip")
		_, e = w.Write(b)
		return e
	}()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(409)
		json.NewEncoder(w).Encode(obj{"error": err.Error()})
	}
}
