package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rydjnet/dhb_auth/internal/httpx"
)

type Config struct{ HTTPAddr string }

type App struct {
	Cfg    Config
	Server *http.Server
}

func New() *App {
	cfg := Config{HTTPAddr: env("HTTP_ADDR", ":8080")}
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpx.Router(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 15 * time.Second}
	return &App{Cfg: cfg, Server: srv}
}

func (a *App) Run() error {
	idle := make(chan struct{})
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.Server.Shutdown(ctx)
		close(idle)
	}()
	if err := a.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	<-idle
	return nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
