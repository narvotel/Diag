package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	addr := flag.Int("port", 9317, "本机端口")
	data := flag.String("data", "var", "独立工作目录")
	config := flag.String("sources", "", "已授权业务模块清单")
	python := flag.String("python", "python", "目标 Python")
	web := flag.String("web", "web/dist", "前端构建目录")
	seed := flag.Bool("example", false, "在空白目录添加独立示例")
	allow := flag.String("allow-source-export", "", "允许离线导出源码的工程名，逗号分隔")
	flag.Parse()
	exe, e := exec.LookPath(*python)
	if e == nil {
		exe, e = filepath.Abs(exe)
	}
	if e != nil && *seed {
		log.Fatal(e)
	}
	var sources []Source
	if *seed {
		sources = append(sources, benchSource())
	}
	h, e := openWithPreset(*data, exe, sources, *config)
	if e != nil {
		log.Fatal(e)
	}
	for _, s := range strings.Split(*allow, ",") {
		h.exportable[strings.TrimSpace(s)] = true
	}
	if *seed {
		h.exportable[benchSource().Name] = true
		if f, e := h.flows(); e != nil {
			log.Fatal(e)
		} else if len(f) == 0 {
			if _, e := h.example(); e != nil {
				log.Fatal(e)
			}
		}
	}
	server := http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", *addr), Handler: h.handler(*web), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Diag · DesignSoft SDK  http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
