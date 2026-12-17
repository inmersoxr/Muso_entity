package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type Memory struct {
	Name            string            `json:"name"`
	Personality     string            `json:"personality"`
	Preferences     map[string]string `json:"preferences"`
	Events          []Event           `json:"events"`
	LastInteraction time.Time         `json:"last_interaction"`
}

type Event struct {
	Kind  string    `json:"kind"`
	Value string    `json:"value,omitempty"`
	At    time.Time `json:"at"`
}

type State struct {
	Name              string    `json:"name"`
	Expression        string    `json:"expression"`
	Attention         float64   `json:"attention"`
	Curiosity         float64   `json:"curiosity"`
	GazeX             float64   `json:"gaze_x"`
	GazeY             float64   `json:"gaze_y"`
	ProviderAvailable bool      `json:"provider_available"`
	Updated           time.Time `json:"updated"`
}

type Runtime struct {
	mu     sync.Mutex
	memory Memory
	state  State
	path   string
	dirty  bool
	until  time.Time
	bus    chan Event
}

func newRuntime(path string) (*Runtime, error) {
	r := &Runtime{path: path, bus: make(chan Event, 64)}
	r.memory = Memory{Name: "Muso", Personality: "Curioso, atento y tranquilo", Preferences: map[string]string{}}
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &r.memory); err != nil {
			return nil, fmt.Errorf("read memory: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if r.memory.Preferences == nil {
		r.memory.Preferences = map[string]string{}
	}
	r.state = State{Name: r.memory.Name, Expression: "awake", Curiosity: 0.6, Updated: time.Now()}
	r.until = time.Now().Add(3 * time.Second)
	r.dirty = true
	return r, nil
}

// save is called with mu held. Rename commits a whole snapshot after syncing its data.
func (r *Runtime) save() error {
	if !r.dirty {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r.memory, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(r.path+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err := os.Rename(r.path+".tmp", r.path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(r.path))
	if err != nil {
		return err
	}
	err = errors.Join(dir.Sync(), dir.Close())
	if err == nil {
		r.dirty = false
	}
	return err
}

func (r *Runtime) apply(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e.At = time.Now()
	r.memory.Events = append(r.memory.Events, e)
	if len(r.memory.Events) > 200 {
		r.memory.Events = r.memory.Events[len(r.memory.Events)-200:]
	}
	r.memory.LastInteraction = e.At
	r.state.Attention = 1
	r.state.Expression = e.Kind
	r.until = e.At.Add(6 * time.Second)
	r.dirty = true
}

func (r *Runtime) tick(now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Updated = now
	r.state.Attention = math.Max(0, r.state.Attention-0.008)
	r.state.Curiosity = 0.5 + 0.25*math.Sin(float64(now.Unix())/180)
	if now.Before(r.until) {
		return
	}
	idle := now.Sub(r.memory.LastInteraction)
	r.state.Expression = "idle"
	if idle > 10*time.Minute {
		r.state.Expression = "rest"
	}
	if now.Hour() >= 23 || now.Hour() < 7 {
		r.state.Expression = "sleep"
	}
	if rand.Float64() < 0.025 && r.state.Expression != "sleep" {
		r.state.Expression = "curious"
		r.state.GazeX = rand.Float64()*2 - 1
		r.state.GazeY = rand.Float64() - 0.5
		r.until = now.Add(3 * time.Second)
	}
}

func (r *Runtime) serve() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, q *http.Request) {
		r.mu.Lock()
		defer r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(r.state)
	})
	mux.HandleFunc("POST /api/event", func(w http.ResponseWriter, q *http.Request) {
		var e Event
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 4096)).Decode(&e); err != nil {
			http.Error(w, "invalid event", 400)
			return
		}
		switch e.Kind {
		case "touch", "presence", "motion", "listening", "thinking", "speaking", "happy", "surprise", "awake", "idle":
		default:
			http.Error(w, "unknown event", 400)
			return
		}
		select {
		case r.bus <- e:
			w.WriteHeader(202)
		default:
			http.Error(w, "event queue full", 503)
		}
	})
	mux.HandleFunc("GET /api/memory", func(w http.ResponseWriter, q *http.Request) {
		r.mu.Lock()
		defer r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(r.memory)
	})
	mux.HandleFunc("DELETE /api/memory/events", func(w http.ResponseWriter, q *http.Request) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.memory.Events = nil
		r.dirty = true
		if err := r.save(); err != nil {
			http.Error(w, "memory write failed", 500)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path != "/" {
			http.NotFound(w, q)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, faceHTML)
	})
	return mux
}

func main() {
	path := flag.String("memory", "memory.json", "persistent memory path")
	addr := flag.String("listen", "127.0.0.1:8790", "local API and simulator address")
	flag.Parse()
	r, err := newRuntime(*path)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	server := &http.Server{Addr: *addr, Handler: r.serve(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Print(err)
			stop()
		}
	}()
	log.Printf("Muso runtime listening on %s", *addr)
	tick := time.NewTicker(200 * time.Millisecond)
	flush := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	defer flush.Stop()
	for {
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			server.Shutdown(shutdown)
			cancel()
			r.mu.Lock()
			err = r.save()
			r.mu.Unlock()
			if err != nil {
				log.Print(err)
			}
			return
		case e := <-r.bus:
			r.apply(e)
		case now := <-tick.C:
			r.tick(now)
		case <-flush.C:
			r.mu.Lock()
			err = r.save()
			r.mu.Unlock()
			if err != nil {
				log.Print(err)
			}
		}
	}
}
