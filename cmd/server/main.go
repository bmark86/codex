package main

import (
	"log"
	"net/http"

	"codex/internal/api"
	"codex/internal/config"
	"codex/internal/data"
	"codex/internal/parser"
	"codex/internal/service"
)

func main() {
	cfg := config.Load()

	fetcher := data.NewFetcher(cfg.RequestTimeout, cfg.RateLimitWindow, cfg.CacheTTL, cfg.UserAgent)
	p := parser.New()
	source := data.NewLottoSource(cfg.SourceURL, fetcher, p)
	lottoService := service.NewLottoService(source)

	handler := api.NewHandler(lottoService, cfg.FrontendOrigin)
	mux := http.NewServeMux()
	handler.Register(mux)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	log.Printf("Server listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
