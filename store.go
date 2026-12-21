package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	bolt "go.etcd.io/bbolt"
)

var missing = errors.New("记录不存在")

type record struct {
	host        *Host
	bucket, key string
}

func (h *Host) path(bucket, key string) record { return record{h, bucket, key} }

// 每次事务独占打开文件，提交后释放句柄。外部调用永远不占用数据库事务。
func (h *Host) tx(update bool, fn func(*bolt.Tx) error) error {
	defer h.hold("storage")()
	db, e := bolt.Open(filepath.Join(h.dir, "diag.db"), 0600, &bolt.Options{Timeout: 5 * time.Second})
	if e != nil {
		return e
	}
	defer db.Close()
	if update {
		return db.Update(fn)
	}
	return db.View(fn)
}
func bucket(tx *bolt.Tx, name string) *bolt.Bucket { return tx.Bucket([]byte(name)) }
func (h *Host) migrate() error {
	return h.tx(true, func(tx *bolt.Tx) error {
		for _, name := range []string{"folders", "projects", "managed", "settings", "flows", "modules", "runs"} {
			if bucket(tx, name) != nil {
				continue
			}
			b, e := tx.CreateBucket([]byte(name))
			if e != nil {
				return e
			}
			if name != "flows" && name != "modules" && name != "runs" {
				continue
			}
			dir := filepath.Join(h.dir, name)
			entries, e := os.ReadDir(dir)
			if os.IsNotExist(e) {
				continue
			}
			if e != nil {
				return e
			}
			for _, item := range entries {
				if !strings.HasSuffix(item.Name(), ".json") {
					continue
				}
				raw, e := os.ReadFile(filepath.Join(dir, item.Name()))
				if e != nil {
					return e
				}
				if !json.Valid(raw) {
					return errors.New("旧记录损坏 " + item.Name())
				}
				if name == "flows" {
					var f Flow
					if e = json.Unmarshal(raw, &f); e != nil {
						return e
					}
					if f.Folder != "" {
						if _, e = ensureFolder(tx, f.Folder); e != nil {
							return e
						}
					}
					if f.Working != nil {
						f.Owner = "迁移前的工作副本"
						raw = bytesOf(f)
					}
				}
				if e = b.Put([]byte(strings.TrimSuffix(item.Name(), ".json")), raw); e != nil {
					return e
				}
			}
		}
		return nil
	})
}
func get[T any](r record) (v T, e error) {
	e = r.host.tx(false, func(tx *bolt.Tx) error {
		b := bucket(tx, r.bucket).Get([]byte(r.key))
		if b == nil {
			return missing
		}
		return json.Unmarshal(b, &v)
	})
	return
}
func (r record) put(v any) error {
	data := bytesOf(v)
	return r.host.tx(true, func(tx *bolt.Tx) error { return bucket(tx, r.bucket).Put([]byte(r.key), data) })
}
func rows[T any](tx *bolt.Tx, table string) ([]T, error) {
	out := []T{}
	e := bucket(tx, table).ForEach(func(_, b []byte) error {
		var v T
		if e := json.Unmarshal(b, &v); e != nil {
			return e
		}
		out = append(out, v)
		return nil
	})
	return out, e
}
func all[T any](h *Host, table string) (out []T, e error) {
	e = h.tx(false, func(tx *bolt.Tx) error { out, e = rows[T](tx, table); return e })
	return
}
func (h *Host) save(f *Flow) error {
	old := f.Stamp
	copy := *f
	copy.Stamp = uid()
	copy.Updated = now()
	e := h.tx(true, func(tx *bolt.Tx) error {
		b := bucket(tx, "flows")
		if v := b.Get([]byte(f.ID)); v != nil {
			var prior Flow
			if err := json.Unmarshal(v, &prior); err != nil {
				return err
			}
			if prior.Stamp != old {
				return errors.New("修订冲突，请刷新后重试")
			}
		}
		var err error
		if copy.Folder != "" {
			copy.Folder, err = ensureFolder(tx, copy.Folder)
			if err != nil {
				return err
			}
		}
		return b.Put([]byte(f.ID), bytesOf(copy))
	})
	if e == nil {
		*f = copy
	}
	return e
}

type Folder struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Parent string `json:"parent"`
	Path   string `json:"path"`
}

func folderPath(tree []Folder, f Folder) (string, error) {
	seen := map[string]bool{}
	names := f.Name
	for f.Parent != "" {
		if seen[f.ID] {
			return "", errors.New("不能移入自身或子孙目录")
		}
		seen[f.ID] = true
		found := false
		for _, parent := range tree {
			if parent.ID == f.Parent {
				f = parent
				names = f.Name + "/" + names
				found = true
				break
			}
		}
		if !found {
			return "", errors.New("父目录不存在")
		}
	}
	return names, nil
}
func validFolder(s string) bool {
	return validKey(s) && s != "." && s != ".." && strings.TrimSpace(s) != ""
}
func ensureFolder(tx *bolt.Tx, path string) (string, error) {
	tree, e := rows[Folder](tx, "folders")
	if e != nil {
		return "", e
	}
	var current Folder
	for _, part := range strings.Split(path, "/") {
		name := strings.TrimSpace(part)
		if !validFolder(name) {
			return "", errors.New("无效目录名")
		}
		next := Folder{Name: name, Parent: current.ID, Path: strings.TrimPrefix(current.Path+"/"+name, "/")}
		for _, f := range tree {
			if f.Parent == current.ID && strings.EqualFold(f.Name, name) {
				next = f
				break
			}
		}
		if next.ID == "" {
			next.ID = uid()
			if e = bucket(tx, "folders").Put([]byte(next.ID), bytesOf(next)); e != nil {
				return "", e
			}
		}
		current = next
	}
	return current.Path, nil
}
func (h *Host) folders(method, id string, data obj) (out any, err error) {
	err = h.tx(method != "GET", func(tx *bolt.Tx) error {
		tree, e := rows[Folder](tx, "folders")
		if e != nil {
			return e
		}
		if method == "GET" && id == "" {
			out = tree
			return nil
		}
		idx := -1
		for i, f := range tree {
			if f.ID == id {
				idx = i
			}
		}
		if method == "POST" && id == "" {
			idx = len(tree)
			tree = append(tree, Folder{ID: uid()})
		} else if idx < 0 {
			return missing
		}
		old := tree[idx]
		f := &tree[idx]
		switch method {
		case "GET":
			out = old
			return nil
		case "DELETE":
			for _, child := range tree {
				if child.Parent == id {
					return errors.New("目录有子目录")
				}
			}
			flows, e := rows[Flow](tx, "flows")
			if e != nil {
				return e
			}
			for _, v := range flows {
				if v.Folder == old.Path {
					return errors.New("目录有流程")
				}
			}
			out = obj{"deleted": id}
			return bucket(tx, "folders").Delete([]byte(id))
		case "POST", "PUT", "PATCH":
			if v, ok := data["name"]; ok {
				f.Name = strings.TrimSpace(text(v))
			}
			if v, ok := data["parent"]; ok {
				f.Parent = text(v)
			}
			if !validFolder(f.Name) {
				return errors.New("无效目录名")
			}
			for _, s := range tree {
				if s.ID != f.ID && s.Parent == f.Parent && strings.EqualFold(s.Name, f.Name) {
					return errors.New("同级目录重名")
				}
			}
		default:
			return errors.New("不支持的目录操作")
		}
		for i, s := range tree {
			tree[i].Path, e = folderPath(tree, s)
			if e != nil {
				return e
			}
			if e = bucket(tx, "folders").Put([]byte(s.ID), bytesOf(tree[i])); e != nil {
				return e
			}
		}
		if old.Path != "" && old.Path != f.Path {
			flows, e := rows[Flow](tx, "flows")
			if e != nil {
				return e
			}
			for _, v := range flows {
				if v.Folder == old.Path || strings.HasPrefix(v.Folder, old.Path+"/") {
					v.Folder = f.Path + strings.TrimPrefix(v.Folder, old.Path)
					v.Stamp = uid()
					v.Updated = now()
					if e = bucket(tx, "flows").Put([]byte(v.ID), bytesOf(v)); e != nil {
						return e
					}
				}
			}
		}
		out = *f
		return nil
	})
	return
}
