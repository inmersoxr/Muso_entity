package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const maxRequest = 128 << 10
const maxResponse = 2 << 20
const identity = "Eres Entity. Muso es tu presencia física y expresiva en el Echo, no una identidad aparte. Conversa en español natural y breve. No afirmes que has realizado acciones o que tienes acceso a herramientas si no es así."

type settings struct {
	endpoint  string
	model     string
	keyFile   string
	user      string
	mode      string
	allowPaid bool
	timeout   time.Duration
}
type bridge struct {
	settings
	client *http.Client
	slots  chan struct{}
}

func loopback(h string) bool {
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func newBridge(s settings) (*bridge, error) {
	u, e := url.Parse(s.endpoint)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && loopback(u.Hostname()))) ||
		!strings.HasSuffix(path.Clean(u.Path), "/v1/chat/completions") {
		return nil, errors.New("endpoint must be HTTPS or loopback HTTP and end in /v1/chat/completions")
	}
	if s.model == "" || len(s.model) > 160 || len(s.user) > 160 || s.timeout < time.Second || s.timeout > 2*time.Minute {
		return nil, errors.New("invalid model, user or timeout")
	}
	switch s.mode {
	case "openrouter":
		if u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "openrouter.ai") || (u.Port() != "" && u.Port() != "443") || s.keyFile == "" {
			return nil, errors.New("OpenRouter requires the official HTTPS host and a key file")
		}
		if !s.allowPaid && (!strings.HasSuffix(s.model, ":free") || s.model == "openrouter/free") {
			return nil, errors.New("choose an explicit :free model, or explicitly allow paid inference")
		}
	case "compatible":
	default:
		return nil, errors.New("provider mode must be openrouter or compatible")
	}
	t := &http.Transport{DialContext: (&net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2: true, TLSHandshakeTimeout: 6 * time.Second, ResponseHeaderTimeout: 20 * time.Second,
		IdleConnTimeout: 45 * time.Second, MaxIdleConns: 4, MaxConnsPerHost: 4}
	return &bridge{settings: s, slots: make(chan struct{}, 1), client: &http.Client{
		Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func readKey(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	f, e := os.Open(name)
	if e != nil {
		return "", errors.New("key file unavailable")
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 4096 || (runtime.GOOS != "windows" && st.Mode().Perm() != 0600) {
		return "", errors.New("key file must be a regular mode-0600 file")
	}
	data, e := io.ReadAll(io.LimitReader(f, 4097))
	k := strings.TrimSpace(string(data))
	if e != nil || k == "" || len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r <= 32 || r > 126 }) >= 0 {
		return "", errors.New("invalid key file")
	}
	return k, nil
}

func fail(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": message, "type": "muso_bridge_error"}})
}

type message struct {
	Role    string
	Content string
}

func (b *bridge) payload(w http.ResponseWriter, r *http.Request) ([]byte, bool, error) {
	var input struct {
		Messages            []message
		Stream              bool
		MaxTokens           int `json:"max_tokens"`
		MaxCompletionTokens int `json:"max_completion_tokens"`
		Temperature         *float64
		User                string
	}
	body := http.MaxBytesReader(w, r.Body, maxRequest)
	defer body.Close()
	d := json.NewDecoder(body)
	if e := d.Decode(&input); e != nil {
		return nil, false, e
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, false, errors.New("trailing JSON")
	}
	if len(input.Messages) == 0 || len(input.Messages) > 48 || len(input.User) > 160 {
		return nil, false, errors.New("bad messages or session identifier")
	}
	msgs := make([]map[string]string, 0, len(input.Messages)+1)
	msgs = append(msgs, map[string]string{"role": "system", "content": identity})
	for _, m := range input.Messages {
		switch m.Role {
		case "system", "developer":
			m.Role = "system"
		case "user", "assistant":
		default:
			return nil, false, errors.New("unsupported role")
		}
		if strings.TrimSpace(m.Content) == "" || len(m.Content) > 16<<10 {
			return nil, false, errors.New("invalid message content")
		}
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	cap := input.MaxCompletionTokens
	if cap <= 0 {
		cap = input.MaxTokens
	}
	if cap <= 0 || cap > 300 {
		cap = 300
	}
	data := map[string]any{"model": b.model, "messages": msgs, "stream": input.Stream, "max_tokens": cap}
	if b.mode == "compatible" {
		user := b.user
		if user == "" {
			user = input.User
		}
		if user != "" {
			data["user"] = user
		}
	}
	if input.Temperature != nil && *input.Temperature >= 0 && *input.Temperature <= 2 {
		data["temperature"] = *input.Temperature
	}
	if b.mode == "openrouter" {
		data["provider"] = map[string]any{"zdr": true, "data_collection": "deny", "sort": "latency"}
		effort := "none"
		if strings.HasPrefix(b.model, "z-ai/glm-5.3") {
			effort = "low"
			// GLM counts reasoning in the output budget, even when hidden.
			data["max_tokens"] = cap + 400
		}
		data["reasoning"] = map[string]any{"effort": effort, "exclude": true}
	}
	enc, e := json.Marshal(data)
	return enc, input.Stream, e
}

func (b *bridge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.Path == "/healthz" && r.Method == "GET" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
		return
	}
	if r.URL.Path != "/v1/chat/completions" {
		fail(w, 404, "not found")
		return
	}
	if r.Method != "POST" {
		w.Header().Set("Allow", "POST")
		fail(w, 405, "POST required")
		return
	}
	// A local web page should not be able to initiate a chargeable turn.
	if r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != "" {
		fail(w, 403, "native loopback client required")
		return
	}
	select {
	case b.slots <- struct{}{}:
		defer func() { <-b.slots }()
	default:
		fail(w, 429, "a voice turn is already active")
		return
	}
	data, stream, e := b.payload(w, r)
	if e != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(e, &tooLarge) {
			fail(w, 413, "request exceeds limit")
		} else {
			fail(w, 400, "invalid chat request")
		}
		return
	}
	k, e := readKey(b.keyFile)
	if e != nil {
		log.Print(e)
		fail(w, 503, "provider credential is not ready")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), b.timeout)
	defer cancel()
	q, e := http.NewRequestWithContext(ctx, "POST", b.endpoint, bytes.NewReader(data))
	if e != nil {
		fail(w, 500, "provider configuration invalid")
		return
	}
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("Accept", "application/json")
	if stream {
		q.Header.Set("Accept", "text/event-stream")
	}
	if k != "" {
		q.Header.Set("Authorization", "Bearer "+k)
	}
	// No retries: after a disconnect the next independent turn creates a fresh request.
	resp, e := b.client.Do(q)
	if e != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			fail(w, 504, "provider timed out")
		} else {
			fail(w, 502, "provider unavailable")
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		code := resp.StatusCode
		if code < 400 || code > 599 {
			code = 502
		}
		fail(w, code, "configured provider rejected the request")
		return
	}
	kind := resp.Header.Get("Content-Type")
	w.Header().Set("Cache-Control", "no-store")
	if stream {
		if !strings.HasPrefix(strings.ToLower(kind), "text/event-stream") {
			fail(w, 502, "provider did not return an event stream")
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			fail(w, 500, "stream flushing not available")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fl.Flush()
		buf := make([]byte, 4096)
		var sent int
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				sent += n
				if sent > maxResponse || ctx.Err() != nil {
					break
				}
				if _, e := w.Write(buf[:n]); e != nil {
					break
				}
				fl.Flush()
			}
			if err != nil {
				break
			}
		}
		return
	}
	data, e = io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if e != nil || len(data) > maxResponse || !json.Valid(data) {
		fail(w, 502, "invalid or oversized provider response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8791", "loopback only")
	endpoint := flag.String("endpoint", "https://openrouter.ai/api/v1/chat/completions", "full provider chat completion URL")
	mode := flag.String("provider", "openrouter", "openrouter or compatible")
	model := flag.String("model", "z-ai/glm-5.3:free", "fixed upstream model")
	key := flag.String("key-file", "", "mode-0600 provider credential path, not contents")
	user := flag.String("user", "", "stable compatible provider session identifier; never sent to OpenRouter")
	paid := flag.Bool("allow-paid", false, "explicitly allow a non-free OpenRouter model")
	timeout := flag.Duration("timeout", 45*time.Second, "entire upstream turn deadline")
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || !loopback(host) {
		log.Fatal("listen must be a numeric loopback address")
	}
	proxy, err := newBridge(settings{*endpoint, *model, *key, *user, *mode, *paid, *timeout})
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *listen, Handler: proxy, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 6 * time.Second,
		WriteTimeout: *timeout + 10*time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(c)
	}()
	log.Printf("Muso conversation bridge listening on %s", *listen)
	if e := server.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
		log.Fatal(fmt.Errorf("listen: %w", e))
	}
}
