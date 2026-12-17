package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const sample = `{"messages":[{"role":"user","content":"Mi perro se llama Sol."},{"role":"assistant","content":"Lo recordaré."},{"role":"user","content":"¿Cómo se llama?"}],"model":"caller-cannot-change-model","user":"caller"} `

func TestCompatibleConversation(t *testing.T) {
	calls := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/v1/chat/completions" {
			t.Error(r.URL)
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("unexpected auth")
		}
		var p struct {
			Model, User string
			Messages    []message
			Stream      bool
		}
		if e := json.NewDecoder(r.Body).Decode(&p); e != nil {
			t.Error(e)
		}
		if p.Model != "entity-local" || p.User != "muso-echo" || len(p.Messages) != 4 {
			t.Errorf("bad payload: %+v", p)
		}
		if p.Messages[0].Role != "system" || !strings.Contains(p.Messages[0].Content, "Entity") || p.Messages[1].Content != "Mi perro se llama Sol." {
			t.Errorf("bad context: %+v", p.Messages)
		}
		if p.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, ": processing\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"Sol\"}}]}\n\n")
			w.(http.Flusher).Flush()
			io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "{\"choices\":[{\"message\":{\"role\":\"assistant\",\"content\":\"Sol\"}}]}")
	}))
	defer up.Close()
	b, e := newBridge(settings{endpoint: up.URL + "/v1/chat/completions", model: "entity-local", mode: "compatible", user: "muso-echo", timeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	for _, stream := range []bool{false, true} {
		req := strings.TrimSpace(sample)
		if stream {
			req = strings.Replace(req, "{", "{\"stream\":true,", 1)
		}
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(req)))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Sol") {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		if stream && (!strings.Contains(w.Body.String(), "[DONE]") || !w.Flushed) {
			t.Fatal("stream not flushed")
		}
	}
	if calls != 2 {
		t.Fatalf("%d upstream calls", calls)
	}
}

func TestOpenRouterNoPaidFallbackAndPrivacy(t *testing.T) {
	s := settings{endpoint: "https://openrouter.ai/api/v1/chat/completions", mode: "openrouter", keyFile: "unused", model: "google/gemini-3.1-flash-lite", timeout: time.Second}
	if _, e := newBridge(s); e == nil {
		t.Fatal("paid model allowed")
	}
	s.model = "z-ai/glm-5.3:free"
	b, e := newBridge(s)
	if e != nil {
		t.Fatal(e)
	}
	raw, _, e := b.payload(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(sample)))
	if e != nil {
		t.Fatal(e)
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	p := out["provider"].(map[string]any)
	if p["zdr"] != true || p["data_collection"] != "deny" || out["model"] != s.model || out["user"] != nil || out["models"] != nil {
		t.Fatal(string(raw))
	}
	s.endpoint = "http://192.168.1.15/v1/chat/completions"
	if _, e = newBridge(s); e == nil {
		t.Fatal("insecure remote accepted")
	}
}

func TestNoRedirectOrRetryAndInvalidInput(t *testing.T) {
	calls := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Redirect(w, r, "/redirected", 307)
	}))
	defer up.Close()
	b, e := newBridge(settings{endpoint: up.URL + "/v1/chat/completions", model: "entity", mode: "compatible", timeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		body, origin string
		status       int
	}{
		{sample, "", 502}, {sample, "https://example.com", 403}, {"{}", "", 400}, {strings.Repeat(" ", maxRequest+1) + sample, "", 413},
	} {
		req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(tc.body))
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		b.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("status %d, want %d", w.Code, tc.status)
		}
	}
	if calls != 1 {
		t.Errorf("%d upstream calls", calls)
	}
}

func TestKeyPermissions(t *testing.T) {
	fn := filepath.Join(t.TempDir(), "key")
	if e := os.WriteFile(fn, []byte("mock-TestOnly\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if key, e := readKey(fn); e != nil || key != "mock-TestOnly" {
		t.Fatal("read failed")
	}
	if runtime.GOOS != "windows" {
		if e := os.Chmod(fn, 0644); e != nil {
			t.Fatal(e)
		}
		if _, e := readKey(fn); e == nil {
			t.Fatal("public key file accepted")
		}
	}
}
