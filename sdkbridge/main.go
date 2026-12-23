// One request per process. No listening socket or database access.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"designsoft.dev/sdk/catalog"
	"designsoft.dev/sdk/composition"
	"designsoft.dev/sdk/studiobridge"
	"designsoft.dev/sdk/target"
)

type share struct {
	Registry, Product, Consumer string
	Ref                         composition.Ref
}

type request struct {
	Share                        share
	Op                           string
	Root, Python, Script, Config string
	Project, Revision            string
	Inputs                       []string
	Lock                         *catalog.EnvLock
	Draft                        studiobridge.Draft
}

func principal() catalog.Principal {
	raw, ok := os.LookupEnv("OLIVE_SDK_GRANTS")
	if !ok {
		raw = "raw.probe,node.use,node.publish"
	}
	p := catalog.Principal{ID: "local", Grants: map[catalog.Permission]bool{}}
	for _, g := range strings.Split(raw, ",") {
		p.Grants[catalog.Permission(strings.TrimSpace(g))] = true
	}
	return p
}

func handle(r request) (any, error) {
	actor := principal()
	var need catalog.Permission
	switch r.Op {
	case "resolve", "export":
		shared := r.Share
		registry, err := composition.LoadShareRegistry(shared.Registry)
		if err != nil {
			return nil, fmt.Errorf("无法读取 SDK 共享授权记录：%w", err)
		}
		grant, err := registry.Resolve(actor, shared.Product, shared.Ref.ProjectID, shared.Consumer, shared.Ref)
		if err != nil {
			return nil, fmt.Errorf("SDK 未授权调用共享节点 %s：%w", shared.Ref.NodeID, err)
		}
		if r.Op == "export" {
			if err = registry.Export(actor, grant); err != nil {
				return nil, fmt.Errorf("SDK 未授权导出共享节点源码 %s：%w", grant.NodeID, err)
			}
		}
		return true, nil
	case "discover":
		d, err := catalog.DiscoverPython(r.Root)
		if err != nil {
			return nil, err
		}
		modules := []string{}
		seen := map[string]bool{}
		for _, c := range d.Candidates {
			m := strings.ReplaceAll(strings.TrimSuffix(c.Module, "/__init__"), "/", ".")
			if !seen[m] {
				seen[m] = true
				modules = append(modules, m)
			}
		}
		return map[string]any{"modules": modules, "diagnostics": d.Diagnostics}, nil
	case "probe":
		need = catalog.Probe
	case "publish":
		need = catalog.Publish
	case "compile", "pin", "use":
		need = catalog.UseNode
	default:
		return nil, fmt.Errorf("未知 SDK 操作")
	}
	if !actor.Allows(need) {
		return nil, fmt.Errorf("SDK 未授权 %s", need)
	}
	switch r.Op {
	case "compile":
		a, issues := studiobridge.CompileTarget(r.Draft, "python")
		if len(issues) > 0 {
			return nil, fmt.Errorf("SDK 编译失败 %s", issues[0].Error())
		}
		return a.Files, nil
	case "probe":
		script := `import runpy,sys,os
script=sys.argv.pop(1)
sys.path[:0]=[os.path.dirname(script),os.path.dirname(os.path.dirname(os.path.dirname(script)))]
runpy.run_path(script,run_name="__main__")`
		data, err := catalog.ProbePython(context.Background(), r.Python, script, []string{r.Script, r.Config}, 60*time.Second)
		if err != nil {
			return nil, fmt.Errorf("探测失败 %w %s", err, data)
		}
		return string(data), nil
	case "pin":
		root, err := filepath.EvalSymlinks(r.Root)
		if err != nil {
			return nil, err
		}
		pin, err := target.Pin(target.Config{Project: r.Project, Revision: r.Revision, Root: root, Python: r.Python, Inputs: r.Inputs})
		if err != nil {
			return nil, err
		}
		project := catalog.Project{ID: r.Project, Root: root, Revision: r.Revision}
		env := catalog.Environment{ID: "python", Python: r.Python, WorkDir: root, DependencyLock: pin}
		if r.Lock != nil {
			if err = catalog.VerifyLock(*r.Lock, project, env); err != nil {
				return nil, fmt.Errorf("工程版本或解释器不符，请核对后重新发布 (%w)", err)
			}
		}
		return catalog.Lock(project, env), nil
	}
	return true, nil
}

func main() {
	var r request
	err := json.NewDecoder(os.Stdin).Decode(&r)
	var data any
	if err == nil {
		data, err = handle(r)
	}
	out := map[string]any{"data": data}
	if err != nil {
		out["error"] = err.Error()
	}
	if json.NewEncoder(os.Stdout).Encode(out) != nil {
		os.Exit(1)
	}
}
