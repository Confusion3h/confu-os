package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed web/*
var assets embed.FS

type job struct {
	ID      string     `json:"id"`
	Prompt  string     `json:"prompt"`
	Agent   string     `json:"agent"`
	State   string     `json:"state"`
	Output  string     `json:"output"`
	Created time.Time  `json:"created"`
	Started *time.Time `json:"started,omitempty"`
}
type snapshot struct {
	Jobs []job `json:"jobs"`
}
type hub struct {
	sync.Mutex
	snapshot
	dir, phone, pc     string
	lastSeen, lastWake time.Time
	wake               func() error
}

func token(s string) bool { b, e := hex.DecodeString(s); return e == nil && len(b) == 32 }
func secret(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func newHub(dir, phone, pc string, wake func() error) (*hub, error) {
	if !token(phone) || !token(pc) || same(strings.ToLower(phone), strings.ToLower(pc)) {
		return nil, errors.New("servono due token distinti da 64 cifre esadecimali")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	h := &hub{dir: dir, phone: phone, pc: pc, wake: wake, snapshot: snapshot{Jobs: []job{}}}
	b, err := os.ReadFile(filepath.Join(dir, "jobs.json"))
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &h.snapshot); err != nil {
		return nil, err
	}
	if h.Jobs == nil {
		h.Jobs = []job{}
	}
	changed := false
	for i := range h.Jobs {
		if h.Jobs[i].State == "running" {
			h.Jobs[i].State = "failed"
			h.Jobs[i].Output = "Hub riavviato. Verifica il risultato direttamente sul PC."
			changed = true
		}
	}
	if changed {
		if err = h.save(h.Jobs); err != nil {
			return nil, err
		}
	}
	return h, nil
}
func (h *hub) save(jobs []job) error {
	data, err := json.Marshal(snapshot{Jobs: jobs})
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(h.dir, ".jobs-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), filepath.Join(h.dir, "jobs.json")); err != nil {
		return err
	}
	h.Jobs = jobs
	return nil
}
func out(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, code int, s string) { out(w, code, map[string]string{"error": s}) }
func (h *hub) auth(key string, fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !same(r.Header.Get("Authorization"), "Bearer "+key) {
			problem(w, 401, "Token non valido.")
			return
		}
		fn(w, r)
	}
}
func read(w http.ResponseWriter, r *http.Request, v any) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		problem(w, 415, "Usa JSON.")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		problem(w, 400, "Richiesta non valida.")
		return false
	}
	return true
}
func (h *hub) handler() http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/app.js", "/app.css", "/manifest.webmanifest", "/icon.svg", "/icon-192.png", "/icon-512.png", "/sw.js":
		default:
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/sw.js" || r.URL.Path == "/" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.FileServer(http.FS(web)).ServeHTTP(w, r)
	}))
	mux.HandleFunc("GET /api/state", h.auth(h.phone, func(w http.ResponseWriter, r *http.Request) {
		h.Lock()
		defer h.Unlock()
		jobs := append([]job{}, h.Jobs...)
		for i, j := 0, len(jobs)-1; i < j; i, j = i+1, j-1 {
			jobs[i], jobs[j] = jobs[j], jobs[i]
		}
		out(w, 200, map[string]any{"online": !h.lastSeen.IsZero() && time.Since(h.lastSeen) < 70*time.Second, "wakeAvailable": h.wake != nil, "jobs": jobs})
	}))
	mux.HandleFunc("POST /api/jobs", h.auth(h.phone, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Prompt string `json:"prompt"`
			Agent  string `json:"agent"`
		}
		if !read(w, r, &req) {
			return
		}
		req.Prompt = strings.TrimSpace(req.Prompt)
		if req.Prompt == "" || len(req.Prompt) > 5000 || !utf8.ValidString(req.Prompt) || (req.Agent != "codex" && req.Agent != "cursor") {
			problem(w, 400, "Scegli Codex o Cursor e scrivi una richiesta (max 5.000 byte).")
			return
		}
		h.Lock()
		defer h.Unlock()
		jobs := append([]job{}, h.Jobs...)
		active := 0
		for _, j := range jobs {
			if j.State == "pending" || j.State == "running" {
				active++
			}
		}
		if active >= 8 {
			problem(w, 429, "Troppe richieste aperte sul PC.")
			return
		}
		if len(jobs) >= 24 {
			for i, j := range jobs {
				if j.State != "pending" && j.State != "running" {
					jobs = append(jobs[:i], jobs[i+1:]...)
					break
				}
			}
		}
		j := job{ID: secret(8), Prompt: req.Prompt, Agent: req.Agent, State: "pending", Created: time.Now().UTC()}
		if h.save(append(jobs, j)) != nil {
			problem(w, 500, "Impossibile salvare la richiesta.")
			return
		}
		out(w, 201, j)
	}))
	mux.HandleFunc("POST /api/wake", h.auth(h.phone, func(w http.ResponseWriter, r *http.Request) {
		h.Lock()
		defer h.Unlock()
		if h.wake == nil {
			problem(w, 503, "Wake-on-LAN non configurato.")
			return
		}
		if time.Since(h.lastWake) < 15*time.Second {
			problem(w, 429, "Aspetta 15 secondi prima di riprovare.")
			return
		}
		h.lastWake = time.Now()
		if h.wake() != nil {
			problem(w, 502, "Il relay non ha inviato il segnale.")
			return
		}
		out(w, 200, map[string]bool{"sent": true})
	}))
	mux.HandleFunc("POST /pc/heartbeat", h.auth(h.pc, func(w http.ResponseWriter, r *http.Request) {
		h.Lock()
		h.lastSeen = time.Now()
		h.Unlock()
		w.WriteHeader(204)
	}))
	mux.HandleFunc("GET /pc/jobs", h.auth(h.pc, func(w http.ResponseWriter, r *http.Request) {
		h.Lock()
		defer h.Unlock()
		a := []job{}
		for _, j := range h.Jobs {
			if j.State == "pending" {
				a = append(a, j)
			}
		}
		out(w, 200, a)
	}))
	mux.HandleFunc("POST /pc/jobs/{id}", h.auth(h.pc, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			State  string `json:"state"`
			Output string `json:"output"`
		}
		if !read(w, r, &req) {
			return
		}
		if len(req.Output) > 15000 {
			problem(w, 400, "Risultato troppo lungo.")
			return
		}
		h.Lock()
		defer h.Unlock()
		jobs := append([]job{}, h.Jobs...)
		for i, j := range jobs {
			if j.ID == r.PathValue("id") {
				if !((j.State == "pending" && (req.State == "running" || req.State == "rejected")) || (j.State == "running" && (req.State == "done" || req.State == "failed"))) {
					problem(w, 409, "Richiesta già gestita o stato incompatibile.")
					return
				}
				if req.State == "running" {
					for _, other := range jobs {
						if other.State == "running" {
							problem(w, 409, "C'è già una richiesta in esecuzione.")
							return
						}
					}
					now := time.Now().UTC()
					j.Started = &now
				}
				j.State = req.State
				j.Output = req.Output
				jobs[i] = j
				if h.save(jobs) != nil {
					problem(w, 500, "Impossibile salvare lo stato.")
					return
				}
				out(w, 200, j)
				return
			}
		}
		problem(w, 404, "Richiesta non trovata.")
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; manifest-src 'self'; connect-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=86400")
		}
		mux.ServeHTTP(w, r)
	})
}
func magic(mac net.HardwareAddr) ([]byte, error) {
	if len(mac) != 6 || mac[0]&1 != 0 || strings.Trim(mac.String(), "0:") == "" {
		return nil, errors.New("serve un indirizzo MAC Ethernet unicast")
	}
	b := make([]byte, 102)
	for i := 0; i < 6; i++ {
		b[i] = 255
	}
	for i := 6; i < len(b); i += 6 {
		copy(b[i:], mac)
	}
	return b, nil
}
func wakeFn(hw, dest string) (func() error, error) {
	if hw == "" && dest == "" {
		return nil, nil
	}
	mac, err := net.ParseMAC(hw)
	if err != nil {
		return nil, err
	}
	b, err := magic(mac)
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(dest)
	if ip == nil || ip.To4() == nil || (!ip.IsPrivate() && !ip.Equal(net.IPv4bcast)) {
		return nil, errors.New("broadcast WOL: usa un IPv4 privato locale o 255.255.255.255")
	}
	return func() error {
		c, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: ip, Port: 9})
		if e != nil {
			return e
		}
		defer c.Close()
		_ = c.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_, e = c.Write(b)
		return e
	}, nil
}
func serve() error {
	bind := env("CONFU_BIND", "127.0.0.1:8080")
	host, _, err := net.SplitHostPort(bind)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	local := host == "localhost" || (ip != nil && ip.IsLoopback())
	cert, key := os.Getenv("CONFU_TLS_CERT"), os.Getenv("CONFU_TLS_KEY")
	if (cert == "") != (key == "") || (!local && cert == "") {
		return errors.New("TLS richiesto per ascoltare fuori da loopback")
	}
	wake, err := wakeFn(os.Getenv("CONFU_WAKE_MAC"), os.Getenv("CONFU_WAKE_BROADCAST"))
	if err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	h, err := newHub(env("CONFU_DATA", filepath.Join(cfg, "confu", "data")), os.Getenv("CONFU_PHONE_TOKEN"), os.Getenv("CONFU_PC_TOKEN"), wake)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: bind, Handler: h.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	fmt.Println("Confu Hub:", bind)
	if cert != "" {
		return srv.ListenAndServeTLS(cert, key)
	}
	return srv.ListenAndServe()
}
