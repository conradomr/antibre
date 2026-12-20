// Server da Antibre: API HTTP + ponte do WhatsApp (whatsmeow) + Postgres.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
)

// App reúne as dependências compartilhadas pelos handlers e pelos eventos.
type App struct {
	cfg         Config
	db          *sql.DB
	ctx         context.Context
	auth        *authState
	client      *whatsmeow.Client
	waContainer *sqlstore.Container

	qr *qrHub

	loginMu sync.Mutex

	avatarMu    sync.Mutex
	avatarFetch map[string]struct{}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := loadConfig()

	db, err := openDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("banco: %v", err)
	}
	defer db.Close()

	if err := migrate(ctx, db); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	app := &App{cfg: cfg, db: db, ctx: ctx, auth: newAuthState(), qr: newQRHub()}
	if err := app.startWhatsApp(ctx); err != nil {
		log.Fatalf("whatsapp: %v", err)
	}
	defer app.waContainer.Close()

	srv := &http.Server{
		Addr:              cfg.BindAddr + ":" + cfg.Port,
		Handler:           app.router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      10 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Antibre disponível em http://%s:%s", cfg.BindAddr, cfg.Port)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("servidor HTTP: %v", err)
		}
	}

	log.Println("encerrando...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	app.client.Disconnect()
}
