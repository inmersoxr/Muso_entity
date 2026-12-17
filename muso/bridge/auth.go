package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

const issuer = "https://auth.openai.com"
const resource = "https://api.openai.com/v1"
const permission = "chatgpt.tokens.use.direct"

type Credentials struct {
	ClientID string    `json:"client_id"`
	Subject  string    `json:"subject"`
	Email    string    `json:"email"`
	Access   string    `json:"access_token"`
	Refresh  string    `json:"refresh_token"`
	IDToken  string    `json:"id_token"`
	Scope    string    `json:"scope"`
	Expiry   time.Time `json:"expiry"`
}

type Attempt struct {
	State, Nonce, Verifier, ClientID, Subject, Cookie string
	Expires                                           time.Time
}

type Auth struct {
	mu                  sync.Mutex
	dir, host, callback string
	credentials         Credentials
	pending             *Attempt
	client              *http.Client
}

func randomValue() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func atomicJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path+".tmp", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err = errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err = os.Rename(path+".tmp", path); err != nil {
		return err
	}
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func newAuth(dir, callback string) (*Auth, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	a := &Auth{dir: dir, callback: callback, client: &http.Client{Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	var host struct {
		ID string `json:"id"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "host.json"))
	if errors.Is(err, os.ErrNotExist) {
		b := make([]byte, 16)
		if _, err = rand.Read(b); err != nil {
			return nil, err
		}
		b[6] = (b[6] & 15) | 64
		b[8] = (b[8] & 63) | 128
		host.ID = fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
		err = atomicJSON(filepath.Join(dir, "host.json"), host)
	} else if err == nil {
		err = json.Unmarshal(data, &host)
	}
	if err != nil || host.ID == "" {
		return nil, fmt.Errorf("host identity could not be loaded")
	}
	a.host = host.ID
	data, err = os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err == nil {
		err = json.Unmarshal(data, &a.credentials)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return a, nil
}

func (a *Auth) start(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	values := make([]string, 4)
	for i := range values {
		v, err := randomValue()
		if err != nil {
			http.Error(w, "random source failed", 500)
			return
		}
		values[i] = v
	}
	p := &Attempt{State: values[0], Nonce: values[1], Verifier: values[2], Cookie: values[3], ClientID: a.credentials.ClientID, Subject: a.credentials.Subject, Expires: time.Now().Add(10 * time.Minute)}
	initial := p.ClientID == ""
	if initial {
		p.ClientID = "dynamic_agent_client"
	}
	digest := sha256.Sum256([]byte(p.Verifier))
	q := url.Values{"client_id": {p.ClientID}, "ext_agent_host_id": {a.host}, "response_type": {"code"}, "redirect_uri": {a.callback}, "scope": {"openid profile email offline_access resource.invoke " + permission}, "resource": {resource}, "state": {p.State}, "nonce": {p.Nonce}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}}
	if initial {
		q.Set("agent_name_hint", "Muso")
	} else if a.credentials.IDToken != "" {
		q.Set("id_token_hint", a.credentials.IDToken)
	}
	a.pending = p
	http.SetCookie(w, &http.Cookie{Name: "muso_oauth", Value: p.Cookie, Path: "/auth/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, issuer+"/api/accounts/authorize?"+q.Encode(), http.StatusFound)
}

type tokenReply struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	IDToken   string `json:"id_token"`
	Scope     string `json:"scope"`
	TokenType string `json:"token_type"`
	Expires   int    `json:"expires_in"`
}

func (a *Auth) exchange(ctx context.Context, form url.Values) (tokenReply, error) {
	var tokens tokenReply
	req, err := http.NewRequestWithContext(ctx, "POST", issuer+"/api/accounts/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return tokens, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := a.client.Do(req)
	if err != nil {
		return tokens, errors.New("token endpoint unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return tokens, fmt.Errorf("token exchange returned HTTP %d", res.StatusCode)
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 128<<10)).Decode(&tokens); err != nil {
		return tokens, errors.New("invalid token response")
	}
	if tokens.Access == "" || tokens.Expires <= 0 || !strings.EqualFold(tokens.TokenType, "Bearer") {
		return tokens, errors.New("incomplete token response")
	}
	return tokens, nil
}

func granted(scope string) bool {
	for _, s := range strings.Fields(scope) {
		if s == permission {
			return true
		}
	}
	return false
}

func (a *Auth) callbackHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.pending
	cookie, err := r.Cookie("muso_oauth")
	if p == nil || err != nil || time.Now().After(p.Expires) || subtle.ConstantTimeCompare([]byte(p.State), []byte(r.URL.Query().Get("state"))) != 1 || subtle.ConstantTimeCompare([]byte(p.Cookie), []byte(cookie.Value)) != 1 {
		http.Error(w, "Invalid or expired authorization attempt", 400)
		return
	}
	a.pending = nil
	http.SetCookie(w, &http.Cookie{Name: "muso_oauth", Value: "", Path: "/auth/", HttpOnly: true, MaxAge: -1, SameSite: http.SameSiteLaxMode})
	if r.URL.Query().Get("error") != "" {
		http.Error(w, "Authorization was declined. No account changed.", 403)
		return
	}
	clientID := r.URL.Query().Get("client_id")
	if p.ClientID == "dynamic_agent_client" {
		if clientID == "" || clientID == "dynamic_agent_client" {
			http.Error(w, "Registration did not return an issued client ID", 400)
			return
		}
	} else {
		if clientID != "" && clientID != p.ClientID {
			http.Error(w, "Client identity mismatch", 400)
			return
		}
		clientID = p.ClientID
	}
	// Retain the issued registration if exchanging the one-time code fails.
	if a.credentials.ClientID == "" {
		a.credentials.ClientID = clientID
		if err = atomicJSON(filepath.Join(a.dir, "credentials.json"), a.credentials); err != nil {
			http.Error(w, "Cannot save registration", 500)
			return
		}
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Authorization code missing", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	tokens, err := a.exchange(ctx, url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {code}, "code_verifier": {p.Verifier}, "redirect_uri": {a.callback}, "resource": {resource}})
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	ctx = oidc.ClientContext(ctx, a.client)
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		http.Error(w, "Identity discovery failed", 502)
		return
	}
	id, err := provider.Verifier(&oidc.Config{ClientID: clientID}).Verify(ctx, tokens.IDToken)
	if err != nil || id.Nonce != p.Nonce || id.Subject == "" || (p.Subject != "" && p.Subject != id.Subject) {
		http.Error(w, "ID token validation failed", 403)
		return
	}
	var identity struct {
		Email string `json:"email"`
	}
	if err = id.Claims(&identity); err != nil {
		http.Error(w, "Identity claims invalid", 403)
		return
	}
	next := Credentials{ClientID: clientID, Subject: id.Subject, Email: identity.Email, Access: tokens.Access, Refresh: tokens.Refresh, IDToken: tokens.IDToken, Scope: tokens.Scope, Expiry: time.Now().Add(time.Duration(tokens.Expires) * time.Second)}
	if err = atomicJSON(filepath.Join(a.dir, "credentials.json"), next); err != nil {
		http.Error(w, "Credential storage failed", 500)
		return
	}
	a.credentials = next
	if !granted(next.Scope) {
		http.Error(w, "Signed in, but ChatGPT plan usage was not granted.", 403)
		return
	}
	fmt.Fprint(w, "Muso connected to your ChatGPT plan. You may close this tab.")
}

func (a *Auth) access(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.credentials
	if !granted(c.Scope) || c.Access == "" {
		return "", errors.New("Continue with ChatGPT is required")
	}
	if time.Now().Add(2 * time.Minute).Before(c.Expiry) {
		return c.Access, nil
	}
	if c.Refresh == "" {
		return "", errors.New("sign in again to renew this session")
	}
	t, err := a.exchange(ctx, url.Values{"grant_type": {"refresh_token"}, "client_id": {c.ClientID}, "refresh_token": {c.Refresh}, "resource": {resource}})
	if err != nil {
		return "", err
	}
	c.Access = t.Access
	c.Expiry = time.Now().Add(time.Duration(t.Expires) * time.Second)
	if t.Refresh != "" {
		c.Refresh = t.Refresh
	}
	if t.Scope != "" {
		c.Scope = t.Scope
	}
	if t.IDToken != "" {
		c.IDToken = t.IDToken
	}
	// Keep the rotating token in memory even if a disk fault prevents durable replacement.
	a.credentials = c
	if err = atomicJSON(filepath.Join(a.dir, "credentials.json"), c); err != nil {
		return "", errors.New("renewed credentials could not be saved")
	}
	if !granted(c.Scope) {
		return "", errors.New("ChatGPT plan permission was removed")
	}
	return c.Access, nil
}
