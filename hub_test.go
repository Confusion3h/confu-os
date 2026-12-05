package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMagic(t *testing.T) {
	mac := net.HardwareAddr{0x18, 0x33, 0x20, 0x48, 0x8c, 0x11}
	b, e := magic(mac)
	if e != nil || len(b) != 102 || !bytes.Equal(b[:6], bytes.Repeat([]byte{255}, 6)) || !bytes.Equal(b[6:], bytes.Repeat(mac, 16)) {
		t.Fatalf("invalid packet: %x %v", b, e)
	}
	for _, a := range []net.HardwareAddr{nil, make([]byte, 6), {1, 2, 3, 4, 5, 6}} {
		if _, e := magic(a); e == nil {
			t.Fatalf("accepted non-unicast MAC %s", a)
		}
	}
	if f, e := wakeFn("", ""); f != nil || e != nil {
		t.Fatal("relay should be disabled by default")
	}
	if _, e := wakeFn(mac.String(), "8.8.8.8"); e == nil {
		t.Fatal("accepted non-LAN destination")
	}
}
func TestHubLifecycle(t *testing.T) {
	p, k := strings.Repeat("a", 64), strings.Repeat("b", 64)
	count := 0
	dir := t.TempDir()
	h, e := newHub(dir, p, k, func() error { count++; return nil })
	if e != nil {
		t.Fatal(e)
	}
	api := h.handler()
	request := func(method, path, key, body string, want int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: got %d wanted %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	for _, asset := range []string{"/", "/app.css", "/app.js", "/manifest.webmanifest", "/icon.svg", "/icon-192.png", "/icon-512.png", "/sw.js"} {
		request("GET", asset, "", "", 200)
	}
	request("GET", "/api/state", "", "", 401)
	request("GET", "/api/state", k, "", 401)
	request("GET", "/pc/jobs", p, "", 401)
	request("POST", "/pc/heartbeat", k, "", 204)
	var state struct{ Online, WakeAvailable bool }
	if e = json.Unmarshal(request("GET", "/api/state", p, "", 200), &state); e != nil || !state.Online || !state.WakeAvailable {
		t.Fatalf("state %+v %v", state, e)
	}
	request("POST", "/api/jobs", p, `{"prompt":"x","agent":"shell"}`, 400)
	request("POST", "/api/jobs", p, `{"prompt":"x","agent":"codex","command":"x"}`, 400)
	var j job
	if e = json.Unmarshal(request("POST", "/api/jobs", p, `{"prompt":"Prova","agent":"codex"}`, 201), &j); e != nil || j.State != "pending" || !idOK(j.ID) {
		t.Fatalf("job %+v %v", j, e)
	}
	request("POST", "/pc/jobs/"+j.ID, p, `{"state":"running"}`, 401)
	request("POST", "/pc/jobs/"+j.ID, k, `{"state":"done"}`, 409)
	request("POST", "/pc/jobs/"+j.ID, k, `{"state":"running"}`, 200)
	request("POST", "/pc/jobs/"+j.ID, k, `{"state":"running"}`, 409)
	request("POST", "/pc/jobs/"+j.ID, k, `{"state":"done","output":"ok"}`, 200)
	request("POST", "/api/wake", p, "", 200)
	request("POST", "/api/wake", p, "", 429)
	if count != 1 {
		t.Fatalf("sent %d signals", count)
	}
	request("POST", "/api/jobs", p, `{"prompt":"altra","agent":"cursor"}`, 201)
	h, e = newHub(dir, p, k, nil)
	if e != nil {
		t.Fatal(e)
	}
	if len(h.Jobs) != 2 || h.Jobs[0].Output != "ok" || h.Jobs[1].State != "pending" {
		t.Fatalf("persisted jobs %+v", h.Jobs)
	}
	info, e := os.Stat(filepath.Join(dir, "jobs.json"))
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("job privacy mode", info, e)
	}
}
func TestClientOrigin(t *testing.T) {
	t.Setenv("CONFU_PC_TOKEN", strings.Repeat("f", 64))
	for _, u := range []string{"http://192.168.10.8", "https://pc.local/somewhere", "https://jane@example.com", "https://pc.local?q=1"} {
		t.Setenv("CONFU_HUB", u)
		if _, err := setupClient(); err == nil {
			t.Fatalf("accepted unsafe origin %s", u)
		}
	}
	for _, u := range []string{"http://127.0.0.1:8080", "https://my-pc.example.test/", "http://[::1]:8080"} {
		t.Setenv("CONFU_HUB", u)
		if _, err := setupClient(); err != nil {
			t.Fatalf("rejected %s: %v", u, err)
		}
	}
}
func TestMethod(t *testing.T) {
	h, e := newHub(t.TempDir(), strings.Repeat("a", 64), strings.Repeat("b", 64), nil)
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	h.handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/wake", nil))
	if w.Code != http.StatusNotFound && w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("invalid GET wake status %d", w.Code)
	}
}
