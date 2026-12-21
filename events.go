package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type session struct {
	label, key string
	admin      bool
}
type sessionKey struct{}

func identity(ctx context.Context) session {
	if s, ok := ctx.Value(sessionKey{}).(session); ok {
		return s
	}
	return session{"本地", "internal", false}
}
func authenticate(w http.ResponseWriter, r *http.Request) *http.Request {
	secret := os.Getenv("DIAG_ADMIN_TOKEN")
	admin := secret != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+secret)) == 1
	key := r.Header.Get("X-Diag-Session")
	if key == "" {
		if c, e := r.Cookie("diag_session"); e == nil {
			key = c.Value
		} else {
			key = uid()
			http.SetCookie(w, &http.Cookie{Name: "diag_session", Value: key, Path: "/api", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 86400 * 30})
		}
	}
	label := strings.TrimSpace(r.Header.Get("X-Diag-Editor"))
	if label == "" {
		label = "本地-" + hash([]byte(key))[:6]
	}
	return r.WithContext(context.WithValue(r.Context(), sessionKey{}, session{label, hash([]byte(key)), admin}))
}

func (h *Host) writeRun(j *Journey) error {
	if err := h.path("runs", j.ID).put(j); err != nil {
		return err
	}
	h.listeners.Range(func(k, v any) bool {
		if v == j.ID {
			select {
			case k.(chan struct{}) <- struct{}{}:
			default:
			}
		}
		return true
	})
	return nil
}
func (h *Host) events(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	updates := make(chan struct{}, 1)
	h.listeners.Store(updates, id)
	defer h.listeners.Delete(updates)
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	emit := func() bool {
		tr, e := get[Trace](h.path("runs", id))
		if e != nil {
			http.NotFound(w, r)
			return true
		}
		raw, _ := json.Marshal(tr)
		if _, e = fmt.Fprintf(w, "id: %s\ndata: %s\n\n", hash(raw), raw); e != nil {
			return true
		}
		return http.NewResponseController(w).Flush() != nil || (tr.Status != "running" && tr.Status != "waiting")
	}
	if emit() {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-updates:
			if emit() {
				return
			}
		case <-tick.C:
			if _, e := fmt.Fprint(w, ": keepalive\n\n"); e != nil || http.NewResponseController(w).Flush() != nil {
				return
			}
		}
	}
}
func sendAsset(w http.ResponseWriter, r *http.Request, b []byte) {
	ext := strings.ToLower(filepath.Ext(r.URL.Query().Get("name")))
	actual := http.DetectContentType(b)
	allowed := map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp", ".gif": "image/gif", ".pdf": "application/pdf", ".txt": "text/plain; charset=utf-8", ".csv": "text/plain; charset=utf-8"}
	kind := allowed[ext]
	if r.URL.Query().Get("name") == "" && strings.HasPrefix(actual, "image/") {
		for _, v := range allowed {
			if actual == v {
				kind = v
			}
		}
	}
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.Header().Set("Content-Disposition", "inline")
	if kind == "" || kind != actual {
		kind = "application/octet-stream"
		w.Header().Set("Content-Disposition", "attachment")
	}
	w.Header().Set("Content-Type", kind)
	w.Write(b)
}
