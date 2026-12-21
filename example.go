package main

import (
	"context"
	sdk "designsoft.dev/sdk/studiobridge"
	"fmt"
)

func benchSource() Source {
	return Source{"检修试验台", "bench", "meter", []string{"Meter", "Meter.read", "correct", "indicate", "over"}, nil}
}
func sample() Flow {
	id := uid()
	p := emptyFlow(id, "冷却回路异常排查")
	p.Graph.Nodes = nil
	add := func(key, k, title, detail string, col, row float64, extra obj) {
		n := node(key, k, title, col*235+35, row*174+40)
		if extra != nil {
			n.Meta["diag"] = extra
		}
		p.Graph.Nodes = append(p.Graph.Nodes, n)
		p.Fields[key] = []sdk.Field{{Key: "detail", Value: detail}}
	}
	call := func(name string, args obj) obj {
		return obj{"project": "检修试验台", "module": "meter", "interface": name, "arguments": args}
	}
	input := func(key string) obj { return obj{"source": "input", "name": key} }
	param := func(key, caption string, base float64) obj {
		return obj{"name": key, "label": caption, "type": "number", "default": base, "required": true}
	}
	constructor := merge(call("Meter", obj{"temperature": input("temperature"), "pressure": input("pressure")}), "object", "sensor")
	add("root", "start", "采集工况", "", 0, 0.5, obj{"inputs": []any{param("temperature", "水温 / ℃", 82), param("pressure", "压力 / MPa", 0.45)}, "slots": obj{"constructs": []any{constructor}}})
	add("pick", "category", "选择排查方向", "检查温度或压力", 1, .5, nil)
	for i, it := range []struct {
		id, measure, unit string
		threshold         float64
	}{{"temperature", "水温", "℃", 75}, {"pressure", "压力", "MPa", .6}} {
		prev := obj{"source": "previous"}
		read := merge(call("Meter.read", obj{"channel": obj{"lit": it.id}}), "object", "sensor")
		show := merge(call("indicate", obj{"reading": prev, "unit": obj{"lit": it.unit}}), "view", "metrics")
		slots := obj{"fetch": read, "process": call("correct", obj{"reading": prev}), "present": show, "decide": call("over", obj{"reading": prev, "limit": obj{"lit": it.threshold}})}
		add(it.id, "investigation", it.measure+"超限", "读取稳定段测量值并与上限比较", 2, float64(i), obj{"slots": slots})
		for k, v := range map[string]string{"acquisition": "试验台传感器", "assessment": fmt.Sprintf("> %g %s", it.threshold, it.unit), "observation": it.measure} {
			p.Fields[it.id] = append(p.Fields[it.id], sdk.Field{Key: k, Value: v})
		}
	}
	add("cause", "conclusion", "冷却能力不足", "", 3, 0, nil)
	add("work", "remediation", "复核换热器", "由现场人员核实换热器状态并记录处置结果。平台不操作设备。", 4, 0, nil)
	add("fixed", "problemSolved", "问题已解决", "", 5, 0, nil)
	add("refer", "escalation", "转交专业组", "", 3, 1, nil)
	link := func(a, b, port string) {
		p.Graph.Edges = append(p.Graph.Edges, sdk.Edge{ID: uid(), Source: a, SourcePort: port, Target: b, TargetPort: "in", Kind: "exec"})
	}
	link("root", "pick", "default")
	for _, key := range []string{"temperature", "pressure"} {
		link("pick", key, "default")
		link(key, "cause", "yes")
		link(key, "refer", "no")
	}
	link("cause", "work", "default")
	link("work", "fixed", "default")
	if err := vocabulary.canonical(&p); err != nil {
		panic(err)
	}
	return Flow{ID: id, Head: p, Releases: []Release{}, Folder: "本地联调"}
}
func (h *Host) example() (Flow, error) {
	f := sample()
	issues, e := h.publish(context.Background(), &f, "独立试验台")
	if e != nil {
		return f, e
	}
	if len(issues) > 0 {
		return f, issues[0]
	}
	e = h.save(&f)
	return f, e
}
