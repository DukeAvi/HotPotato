package integration

import (
	"fmt"
	"github.com/dukeavi/hotpotato/internal/config"
	"github.com/dukeavi/hotpotato/internal/proxy"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIntegrity(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%s %s %s %s", r.Method, r.URL.RequestURI(), r.Header.Get("X-Token"), body)
	}))
	defer up.Close()
	cfg, err := config.Load(strings.NewReader(fmt.Sprintf(`{"backends":[{"url":%q,"weight":1}]}`, up.URL)))
	if err != nil {
		t.Fatal(err)
	}
	p := proxy.New(cfg)
	defer p.Close()
	r := httptest.NewRequest("POST", "/path?q=x", strings.NewReader("hello"))
	r.Header.Set("X-Token", "key")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	if got := w.Body.String(); got != "POST /path?q=x key hello" {
		t.Fatal(got)
	}
}
