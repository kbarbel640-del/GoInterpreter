// Package webdashboard provides a Go HTTP server that serves the React
// dashboard and exposes a REST API backed by the memory store and config.
package webdashboard

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/memory"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// Server is the web dashboard HTTP server.
type Server struct {
	store  memory.Store
	cfg    *utils.Config
	port   int
	router *http.ServeMux
}

// New creates a new web dashboard server.
func New(store memory.Store, cfg *utils.Config, port int) *Server {
	if port <= 0 {
		port = 8080
	}
	return &Server{
		store: store,
		cfg:   cfg,
		port:  port,
	}
}

// Start runs the HTTP server until the context is cancelled or a signal is received.
func (s *Server) Start(ctx context.Context) error {
	s.router = http.NewServeMux()
	s.registerAPIRoutes()
	s.registerStaticRoutes()

	handler := s.loggingMiddleware(s.router)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: handler,
	}

	// Graceful shutdown on signals.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("GoInterpreter web dashboard running on http://localhost:%d", s.port)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutting down web dashboard...")
	case <-stop:
		log.Println("Received shutdown signal...")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("web dashboard server error: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// registerAPIRoutes mounts all REST API endpoints under /api/.
func (s *Server) registerAPIRoutes() {
	s.router.HandleFunc("/api/providers", s.handleProviders())
	s.router.HandleFunc("/api/providers/active", s.handleSetActiveProvider())
	s.router.HandleFunc("/api/sessions", s.handleSessions())
	s.router.HandleFunc("/api/sessions/", s.handleSessionDetail())
	s.router.HandleFunc("/api/decisions", s.handleDecisions())
	s.router.HandleFunc("/api/decisions/", s.handleDecisionDetail())
	s.router.HandleFunc("/api/learnings", s.handleLearnings())
	s.router.HandleFunc("/api/learnings/", s.handleLearningDetail())
	s.router.HandleFunc("/api/macros", s.handleMacros())
	s.router.HandleFunc("/api/macros/", s.handleMacroDetail())
	s.router.HandleFunc("/api/search", s.handleSearch())
	s.router.HandleFunc("/api/stats", s.handleStats())
	s.router.HandleFunc("/api/settings", s.handleSettings())
}

// registerStaticRoutes serves the embedded React SPA.
func (s *Server) registerStaticRoutes() {
	staticFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		log.Printf("Warning: could not load embedded dashboard files: %v", err)
		s.router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Dashboard assets not embedded", http.StatusServiceUnavailable)
		})
		return
	}

	fileServer := http.FileServer(http.FS(staticFS))

	s.router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// API routes are handled by the explicit registrations above, but catch
		// any remaining /api paths just in case.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		// Serve a real embedded file (assets, favicon, index.html) directly so it
		// gets the correct Content-Type. io/fs paths are unrooted, so the leading
		// slash must be trimmed — otherwise fs.Stat always fails and every request
		// (including /assets/*.js) falls through to index.html, breaking the SPA.
		// "/" trims to "" and falls through to the SPA index below.
		fsPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if fsPath != "" && fsPath != "." {
			if _, err := fs.Stat(staticFS, fsPath); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// Otherwise fall back to index.html for SPA routing.
		index, err := staticFS.Open("index.html")
		if err != nil {
			http.Error(w, "index.html not found", http.StatusInternalServerError)
			return
		}
		defer index.Close()

		stat, err := index.Stat()
		if err != nil {
			http.Error(w, "could not stat index.html", http.StatusInternalServerError)
			return
		}

		rs, ok := index.(io.ReadSeeker)
		if !ok {
			http.Error(w, "index.html not seekable", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", stat.ModTime(), rs)
	})
}

// loggingMiddleware logs each request.
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
