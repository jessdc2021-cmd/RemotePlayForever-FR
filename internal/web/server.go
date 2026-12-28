package web

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"partage/internal/core"
	"strings"
	"sync"
	"time"
)

type Session struct {
	ID       string           `json:"id"`
	Approved bool             `json:"approved"`
	Perm     core.Permissions `json:"permissions"`
}
type Server struct {
	Hub           *core.Hub
	Invite, Admin string
	Origin        string
	mu            sync.Mutex
	sessions      map[string]Session
	page          []byte
}

func New(h *core.Hub, page []byte) (*Server, error) {
	a := make([]byte, 32)
	b := make([]byte, 32)
	if _, e := rand.Read(a); e != nil {
		return nil, e
	}
	if _, e := rand.Read(b); e != nil {
		return nil, e
	}
	return &Server{Hub: h, Invite: hex.EncodeToString(a), Admin: hex.EncodeToString(b), sessions: map[string]Session{}, page: page}, nil
}
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(s.page)
			return
		}
		if r.URL.Path == "/admin" {
			s.admin(w, r)
			return
		}
		http.NotFound(w, r)
	})
	m.HandleFunc("/api/join", s.join)
	m.HandleFunc("/api/input", s.input)
	m.HandleFunc("/api/guests", s.guests)
	m.HandleFunc("/api/approve", s.approve)
	m.HandleFunc("/api/revoke", s.revoke)
	m.HandleFunc("/api/kill", func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(w, r) {
			return
		}
		s.Hub.ReleaseAll()
		w.WriteHeader(204)
	})
	return m
}
func (s *Server) authorized(w http.ResponseWriter, r *http.Request) bool {
	if !isLoopback(r.RemoteAddr) {
		http.Error(w, "Administration locale uniquement", 403)
		return false
	}
	if !s.originOK(r) {
		http.Error(w, "Origine refusée", 403)
		return false
	}
	if !equal(r.Header.Get("X-Admin"), s.Admin) {
		http.Error(w, "Accès admin refusé", 401)
		return false
	}
	return true
}
func (s *Server) originOK(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	return s.Origin != "" && o == s.Origin
}
func equal(a, b string) bool {
	return len(a) == len(b) && strings.EqualFold(hex.EncodeToString(sha256sum([]byte(a))), hex.EncodeToString(sha256sum([]byte(b))))
}
func sha256sum(b []byte) []byte { x := sha256.Sum256(b); return x[:] }
func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || !s.originOK(r) || !equal(r.Header.Get("X-Invite"), s.Invite) {
		http.Error(w, "Invitation invalide", 403)
		return
	}
	id := r.Header.Get("X-Guest")
	if len(id) < 16 || len(id) > 80 {
		http.Error(w, "Identifiant invalide", 400)
		return
	}
	s.mu.Lock()
	if _, ok := s.sessions[id]; !ok {
		s.sessions[id] = Session{ID: id}
		s.Hub.Join(id)
	}
	s.mu.Unlock()
	w.WriteHeader(202)
}
func (s *Server) input(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || !s.originOK(r) || !equal(r.Header.Get("X-Invite"), s.Invite) {
		http.Error(w, "Invitation ou origine invalide", 403)
		return
	}
	id := r.Header.Get("X-Guest")
	s.mu.Lock()
	g, ok := s.sessions[id]
	s.mu.Unlock()
	if !ok || !g.Approved {
		http.Error(w, "En attente d’approbation", 403)
		return
	}
	var st core.GuestState
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&st); e != nil {
		http.Error(w, "État invalide", 400)
		return
	}
	if e := s.Hub.Update(id, st); e != nil {
		http.Error(w, e.Error(), 409)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) guests(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := make([]Session, 0, len(s.sessions))
	for _, x := range s.sessions {
		a = append(a, x)
	}
	json.NewEncoder(w).Encode(a)
}

type approval struct {
	ID          string           `json:"id"`
	Permissions core.Permissions `json:"permissions"`
}

func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	var a approval
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&a) != nil {
		http.Error(w, "Requête invalide", 400)
		return
	}
	s.mu.Lock()
	g, ok := s.sessions[a.ID]
	if ok {
		g.Approved = true
		g.Perm = a.Permissions
		s.sessions[a.ID] = g
	}
	s.mu.Unlock()
	if !ok || !s.Hub.Approve(a.ID, a.Permissions) {
		http.Error(w, "Invité inconnu", 404)
		return
	}
	w.WriteHeader(204)
}
func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	id := r.URL.Query().Get("id")
	s.mu.Lock()
	g, ok := s.sessions[id]
	if ok {
		g.Approved = false
		g.Perm = core.Permissions{}
		s.sessions[id] = g
	}
	s.mu.Unlock()
	if ok {
		s.Hub.Revoke(id)
	}
	w.WriteHeader(204)
}
func (s *Server) admin(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r.RemoteAddr) {
		http.Error(w, "Administration locale uniquement", 403)
		return
	}
	if !s.originOK(r) {
		http.Error(w, "Origine refusée", 403)
		return
	}
	if !equal(r.URL.Query().Get("secret"), s.Admin) {
		http.Error(w, "Secret admin requis dans URL", 401)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>Hôte — Partage</title><style>body{background:#171a13;color:#f2eedf;font:16px Georgia;max-width:900px;margin:5vh auto}button{padding:9px;background:#d5ff5f;border:0}article{border:1px solid #4a4e3c;padding:18px;margin:12px 0}code{color:#d5ff5f}</style><h1>Console de l’hôte</h1><p id="state">Liste des invités</p><div id="list"></div><button onclick="fetch('/api/kill',{method:'POST',headers:{'X-Admin':key}}).then(()=>alert('Entrées libérées'))">LIBÉRER TOUTES LES ENTRÉES</button><script>const key=new URLSearchParams(location.search).get('secret');async function refresh(){let a=await fetch('/api/guests',{headers:{'X-Admin':key}}).then(r=>r.json());document.querySelector('#list').innerHTML=a.map(g=>`+"`"+`<article><code>${g.id}</code> — ${g.approved?'autorisé':'en attente'}<p><label><input type="checkbox" id="k${g.id}"> Clavier</label> <label><input type="checkbox" id="m${g.id}"> Souris</label> <label><input type="checkbox" id="p${g.id}"> Manette (non prise en charge)</label></p><button onclick="fetch('/api/approve',{method:'POST',headers:{'Content-Type':'application/json','X-Admin':key},body:JSON.stringify({id:'${g.id}',permissions:{keyboard:document.querySelector('#k${g.id}').checked,mouse:document.querySelector('#m${g.id}').checked,gamepad:document.querySelector('#p${g.id}').checked}})}).then(refresh)">Approuver</button> <button onclick="fetch('/api/revoke?id=${g.id}',{method:'POST',headers:{'X-Admin':key}}).then(refresh)">Révoquer</button></article>`+"`"+`).join('')};refresh();setInterval(refresh,3000)</script>`)
}
func (s *Server) Run(listen string) error {
	if listen != "127.0.0.1:0" && !strings.HasPrefix(listen, "127.0.0.1:") {
		fmt.Fprintln(os.Stderr, "ATTENTION : écoute réseau demandée explicitement ; pare-feu/VPN requis")
	}
	ln, e := net.Listen("tcp", listen)
	if e != nil {
		return e
	}
	s.Origin = "https://" + host(ln.Addr()) + ":" + port(ln.Addr())
	cert, e := makeCert()
	if e != nil {
		return e
	}
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}}
	fmt.Printf("URL admin: https://127.0.0.1:%s/admin?secret=%s\n", port(ln.Addr()), s.Admin)
	fmt.Printf("Lien invité: https://%s:%s/?invite=%s\n", host(ln.Addr()), port(ln.Addr()), s.Invite)
	return srv.ServeTLS(ln, "", "")
}
func isLoopback(remote string) bool {
	h, _, e := net.SplitHostPort(remote)
	return e == nil && net.ParseIP(h) != nil && net.ParseIP(h).IsLoopback()
}
func port(a net.Addr) string { _, p, _ := net.SplitHostPort(a.String()); return p }
func host(a net.Addr) string {
	h, _, _ := net.SplitHostPort(a.String())
	if h == "0.0.0.0" {
		return "127.0.0.1"
	}
	return h
}
func makeCert() (tls.Certificate, error) { return selfSigned() }

