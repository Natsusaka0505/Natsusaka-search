package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"natsusaka-search/api"
	"natsusaka-search/internal/config"
	"natsusaka-search/internal/embedding"
	"natsusaka-search/internal/es"
	"natsusaka-search/internal/search"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	search.Handler{
		Config: cfg,
		ES:     es.New(cfg.Elasticsearch, cfg.Search),
		Model:  embedding.New(cfg.Embedding),
	}.Register(mux)
	api.Register(mux)
	static(mux, cfg.HTTP.WebDir)

	server := &http.Server{
		Addr: cfg.HTTP.Addr, Handler: mux,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}()
	log.Printf("Natsusaka Search listening on http://%s (Swagger at /docs/)", cfg.HTTP.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func static(mux *http.ServeMux, dir string) {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		mux.Handle("GET /", http.FileServer(http.Dir(dir)))
		return
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("Natsusaka Search API\nRun make web from the project root or build the frontend.\nSwagger UI: /docs/\n"))
	})
}
