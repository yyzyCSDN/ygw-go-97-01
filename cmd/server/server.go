package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"coalconveyor/internal/console"
	"coalconveyor/internal/event"
)

type Server struct {
	addr    string
	webDir  string
	console *console.Console
	bus     *event.Bus
	httpSrv *http.Server
}

func NewServer(addr string, webDir string, cons *console.Console, bus *event.Bus) *Server {
	s := &Server{
		addr:    addr,
		webDir:  webDir,
		console: cons,
		bus:     bus,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.handleRoot)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/summary", s.handleSummary)
	mux.HandleFunc("POST /api/line/start", s.handleLineStart)
	mux.HandleFunc("POST /api/line/stop", s.handleLineStop)
	mux.HandleFunc("POST /api/line/autostop", s.handleLineAutoStop)
	mux.HandleFunc("POST /api/belts/local", s.handleSetLocal)
	mux.HandleFunc("POST /api/sensors/report", s.handleSensorReport)
	mux.HandleFunc("POST /api/trip/reset", s.handleTripReset)
	mux.HandleFunc("POST /api/recover", s.handleRecover)
	mux.HandleFunc("POST /api/records/rotate", s.handleRotateRecords)
	mux.HandleFunc("GET /api/records", s.handleRecords)
	mux.HandleFunc("GET /api/alarms", s.handleAlarms)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /ws/console", s.handleConsoleStream)
	s.httpSrv = &http.Server{Addr: addr, Handler: mux}
	return s
}

func (s *Server) Start() error {
	ln, err := netListen(s.addr)
	if err != nil {
		return err
	}
	go func() {
		_ = s.httpSrv.Serve(ln)
	}()
	return nil
}

func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.httpSrv.Shutdown(ctx)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.webDir, "console.html")
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "console page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
