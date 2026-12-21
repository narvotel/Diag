package main

import (
	"designsoft.dev/sdk/catalog"
	"errors"
	"net/http"
	"os"
	"regexp"
	"strings"
)

// 目录只列出授权符号。按需请求签名，避免浏览流程库时导入业务模块。
func (h *Host) directory(r *http.Request, id string) (any, error) {
	result := []obj{}
	for _, b := range h.businesses() {
		if id != "" {
			if b.ID != id {
				continue
			}
			q := r.URL.Query()
			src, e := b.module(q.Get("module"))
			if e != nil {
				return nil, catalog.ErrDenied
			}
			c, e := b.inspect(r.Context(), src, q.Get("symbol"))
			if e != nil {
				return nil, errors.New("未授权或无法核对接口签名，请联系工程管理员")
			}
			args := []obj{}
			for _, p := range c.Parameters {
				t := "unknown"
				switch p.Type {
				case "int", "str", "bool", "float", "list", "dict", "number", "text", "boolean", "object", "array", "integer", "string", "json", "datetime", "file":
					t = p.Type
				}
				args = append(args, obj{"name": p.Name, "type": t, "required": p.Required, "hasDefault": p.HasDefault, "keywordSupported": p.KeywordSupported})
			}
			return obj{"kind": c.Kind, "parameters": args, "keywordSupported": c.KeywordSupported}, nil
		}
		views, e := h.published(b.ID, true)
		if e != nil {
			return nil, errors.New("无法读取发布目录")
		}
		d, _ := catalog.DiscoverPython(b.Root)
		direct := []obj{}
		for _, s := range b.sources() {
			for _, name := range s.Exports {
				if strings.HasPrefix(name, "_") || strings.Contains(name, "._") {
					continue
				}
				kind := catalog.Function
				if strings.Contains(name, ".") {
					kind = catalog.InstanceMethod
				}
				for _, c := range d.Candidates {
					if strings.ReplaceAll(c.Module, "/", ".") == s.Module && c.Name == name {
						kind = c.Kind
						break
					}
				}
				direct = append(direct, obj{"name": name, "module": s.Module, "kind": kind})
			}
		}
		result = append(result, obj{"id": b.ID, "name": b.Name, "managed": views, "direct": direct})
	}
	if id != "" {
		return nil, missing
	}
	return result, nil
}

// Only approved public input defaults can be copied into an author draft.
// Keep sensitive values host-side, including values in nested collections.
var privateKey = regexp.MustCompile(`(?i)password|passwd|secret|token|credential|api[_-]?key|private[_-]?key|密钥|密码|凭据`)
var privatePath = regexp.MustCompile(`(?i)(^|[ =])([a-z]:[\\/]|/|\\\\|~[\\/]|file:|bearer )`)

func publicDefault(key string, value any) bool {
	if privateKey.MatchString(key) {
		return false
	}
	switch v := value.(type) {
	case string:
		if privatePath.MatchString(v) {
			return false
		}
		for _, k := range []string{"DIAG_ADMIN_TOKEN", "DIAG_REVIEW_TOKEN"} {
			if token := os.Getenv(k); token != "" && strings.Contains(v, token) {
				return false
			}
		}
	case map[string]any:
		for k, x := range v {
			if !publicDefault(k, x) {
				return false
			}
		}
	case []any:
		for _, x := range v {
			if !publicDefault("", x) {
				return false
			}
		}
	}
	return true
}
