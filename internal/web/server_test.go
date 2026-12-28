package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"partage/internal/core"
	"strings"
	"testing"
	"time"
)

type sink struct{}

func (sink) Apply([]string, int, int, bool) {}
func TestRealHTTPSClientProtocolWithFakePorts(t *testing.T) {
	page, e := os.ReadFile("../../web/guest.html")
	if e != nil {
		t.Fatal(e)
	}
	hub := core.New(sink{}, time.Second)
	s, e := New(hub, page)
	if e != nil {
		t.Fatal(e)
	}
	ts := httptest.NewTLSServer(s.Handler())
	defer ts.Close()
	client := ts.Client()
	req, _ := http.NewRequest("POST", ts.URL+"/api/join", nil)
	req.Header.Set("X-Invite", s.Invite)
	req.Header.Set("X-Guest", "guest-identifier-123")
	res, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	if res.StatusCode != 202 {
		t.Fatal(res.Status)
	}
	res.Body.Close()
	approve := httptest.NewRequest("POST", "/api/approve", nil)
	approve.RemoteAddr = "127.0.0.1:12345"
	approve.Header.Set("X-Admin", s.Admin)
	rec := httptest.NewRecorder()
	body := `{"id":"guest-identifier-123","permissions":{"keyboard":true,"mouse":true}}`
	approve.Body = ioNop(body)
	s.Handler().ServeHTTP(rec, approve)
	if rec.Code != 204 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
func ioNop(s string) io.ReadCloser { return io.NopCloser(strings.NewReader(s)) }
