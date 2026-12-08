package main

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"html/template"
	"os"
	"os/signal"
	"syscall"
	"time"
    "log/slog"
	
    "URL/handlers"
	"URL/internal"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	port := cmp.Or(os.Getenv("PORT"), "8080")
	baseURL := cmp.Or(os.Getenv("BASE_URL"), "http://localhost:"+port)

	tmpl, err := template.ParseFiles("web/index.html")
	if err != nil {
		log.Error("parse template error", "err", err)
		os.Exit(1)
	}

	store := internal.NewMemoryStore()
	h := handlers.NewHandler(store, tmpl, baseURL, log)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем сервер в фоне, чтобы не блокировать обработку сигналов ОС
	go func() {
		log.Info("server started", "addr", srv.Addr, "base_url", baseURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen and serve error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown error", "err", err)
	}
}
