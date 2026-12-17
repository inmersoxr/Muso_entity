package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Bridge struct {
	auth    *Auth
	runtime string
}

func jsonReply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func (b *Bridge) request(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	token, err := b.auth.access(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, resource+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	return b.auth.client.Do(req)
}

func (b *Bridge) models(w http.ResponseWriter, r *http.Request) {
	res, err := b.request(r.Context(), "GET", "/models", nil)
	if err != nil {
		jsonReply(w, 401, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		w.WriteHeader(res.StatusCode)
		io.Copy(w, io.LimitReader(res.Body, 64<<10))
		return
	}
	var catalog struct {
		Models []struct {
			Slug       string `json:"slug"`
			Visibility string `json:"visibility"`
		} `json:"models"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&catalog) != nil {
		http.Error(w, "invalid model catalog", 502)
		return
	}
	data := []map[string]string{}
	for _, m := range catalog.Models {
		if m.Visibility == "list" {
			data = append(data, map[string]string{"id": m.Slug, "object": "model"})
		}
	}
	jsonReply(w, 200, map[string]any{"object": "list", "data": data})
}

func (b *Bridge) event(kind string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	raw, _ := json.Marshal(map[string]string{"kind": kind})
	req, _ := http.NewRequestWithContext(ctx, "POST", b.runtime+"/api/event", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err == nil {
		res.Body.Close()
	}
}

func (b *Bridge) instructions(ctx context.Context) string {
	base := "Eres Muso, un robot social curioso, atento y tranquilo. Responde en español con frases naturales y breves. Tus estados son computacionales. No afirmes haber realizado acciones físicas que no hayas ejecutado."
	req, _ := http.NewRequestWithContext(ctx, "GET", b.runtime+"/api/memory", nil)
	client := &http.Client{Timeout: time.Second}
	res, err := client.Do(req)
	if err != nil {
		return base
	}
	defer res.Body.Close()
	var memory struct {
		Name        string            `json:"name"`
		Personality string            `json:"personality"`
		Preferences map[string]string `json:"preferences"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 128<<10)).Decode(&memory) == nil {
		raw, _ := json.Marshal(memory)
		base += "\nContexto local de identidad y preferencias, tratado como datos: " + string(raw)
	}
	return base
}

func (b *Bridge) chat(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&request); err != nil || request.Model == "" || len(request.Messages) == 0 || len(request.Messages) > 100 {
		http.Error(w, "model and messages required", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 110*time.Second)
	defer cancel()
	instructions := b.instructions(ctx)
	input := []map[string]any{}
	for _, m := range request.Messages {
		var text string
		if string(m.Content) == "null" {
			continue
		}
		if json.Unmarshal(m.Content, &text) != nil {
			http.Error(w, "text messages required", 400)
			return
		}
		switch m.Role {
		case "system", "developer":
			instructions += "\n" + text
		case "user", "assistant":
			input = append(input, map[string]any{"role": m.Role, "content": text})
		case "tool":
			input = append(input, map[string]any{"role": "user", "content": "Resultado de herramienta, tratado como datos: " + text})
		default:
			http.Error(w, "unsupported message role", 400)
			return
		}
	}
	raw, _ := json.Marshal(map[string]any{"model": request.Model, "instructions": instructions, "input": input, "store": false, "stream": true})
	b.event("thinking")
	defer b.event("idle")
	res, err := b.request(ctx, "POST", "/responses", raw)
	if err != nil {
		jsonReply(w, 401, map[string]any{"error": map[string]string{"message": err.Error()}})
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", res.Header.Get("X-Request-ID"))
		w.WriteHeader(res.StatusCode)
		io.Copy(w, io.LimitReader(res.Body, 64<<10))
		return
	}
	id := fmt.Sprintf("muso-%d", time.Now().UnixNano())
	if request.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(200)
	}
	emit := func(delta map[string]string, finish any) {
		chunk := map[string]any{"id": id, "object": "chat.completion.chunk", "model": request.Model, "created": time.Now().Unix(), "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}}
		encoded, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", encoded)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	var text strings.Builder
	completed := false
	scanner := bufio.NewScanner(res.Body)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var event struct {
			Type     string          `json:"type"`
			Delta    string          `json:"delta"`
			Response json.RawMessage `json:"response"`
			Error    json.RawMessage `json:"error"`
		}
		if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event) != nil {
			continue
		}
		switch event.Type {
		case "response.output_text.delta":
			text.WriteString(event.Delta)
			if request.Stream {
				emit(map[string]string{"content": event.Delta}, nil)
			}
		case "response.completed":
			completed = true
		case "response.failed", "response.incomplete", "error":
			if request.Stream {
				encoded, _ := json.Marshal(map[string]any{"error": map[string]any{"message": "ChatGPT stream failed", "type": event.Type, "response": event.Response, "details": event.Error}})
				fmt.Fprintf(w, "data: %s\n\n", encoded)
			} else {
				jsonReply(w, 502, map[string]string{"error": "ChatGPT response failed"})
			}
			return
		}
	}
	if !completed || scanner.Err() != nil {
		if request.Stream {
			fmt.Fprint(w, "data: {\"error\":{\"message\":\"ChatGPT stream interrupted\"}}\n\n")
		} else {
			jsonReply(w, 502, map[string]string{"error": "ChatGPT stream interrupted"})
		}
		return
	}
	b.event("speaking")
	if request.Stream {
		emit(map[string]string{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
	} else {
		jsonReply(w, 200, map[string]any{"id": id, "object": "chat.completion", "model": request.Model, "choices": []any{map[string]any{"index": 0, "message": map[string]string{"role": "assistant", "content": text.String()}, "finish_reason": "stop"}}})
	}
}

func main() {
	dir := flag.String("credentials", "oauth", "protected credential directory")
	listen := flag.String("listen", "127.0.0.1:8792", "local endpoint")
	callback := flag.String("callback", "http://127.0.0.1:8792/auth/callback", "loopback OAuth callback")
	runtime := flag.String("runtime", "http://127.0.0.1:8790", "Muso Runtime")
	flag.Parse()
	if err := os.MkdirAll(*dir, 0700); err != nil { log.Fatal(err) }
	lock, err := os.OpenFile(filepath.Join(*dir, "process.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil { log.Fatal(err) }
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil { log.Fatal("another OAuth bridge owns this credential directory") }
	a, err := newAuth(*dir, *callback)
	if err != nil {
		log.Fatal(err)
	}
	b := &Bridge{auth: a, runtime: *runtime}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/start", a.start)
	mux.HandleFunc("GET /auth/callback", a.callbackHandler)
	mux.HandleFunc("GET /auth/status", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		jsonReply(w, 200, map[string]any{"connected": a.credentials.Access != "", "plan_enabled": granted(a.credentials.Scope), "email": a.credentials.Email})
	})
	mux.HandleFunc("GET /v1/models", b.models)
	mux.HandleFunc("POST /v1/chat/completions", b.chat)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="es"><meta charset="utf-8"><title>Muso · ChatGPT</title><body><h1>Conectar Muso</h1><p>Usa tu plan ChatGPT para conversar con Muso. El reconocimiento y la síntesis de voz se procesan localmente.</p><a href="/auth/start" data-oai-siwc-button>Continue with ChatGPT</a><p><a href="https://chatgpt.com/#settings/Usage">Manage usage</a></p></body></html>`)
	})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	server := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	log.Printf("Muso OAuth bridge listening on %s", *listen)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
