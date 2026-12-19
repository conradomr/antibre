// Lime server: API HTTP + whatsmeow + SQLite. Serve o client compilado.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
)

// App reúne as dependências compartilhadas pelos handlers e pelos eventos.
type App struct {
	client *whatsmeow.Client
	db     *sql.DB
	ctx    context.Context
	auth   *authState

	qrMu sync.RWMutex
	qr   string

	loginMu sync.Mutex
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(dataDir(), 0o755); err != nil {
		log.Fatalf("criar pasta de dados %s: %v", dataDir(), err)
	}

	db, err := openDB(ctx, filepath.Join(dataDir(), "lime.db"))
	if err != nil {
		log.Fatalf("abrir banco do Lime: %v", err)
	}
	defer db.Close()

	container, err := sqlstore.New(ctx, "sqlite", sqliteDSN(filepath.Join(dataDir(), "whatsmeow.db")), waLog.Stdout("Database", "WARN", true))
	if err != nil {
		log.Fatalf("abrir sessão do whatsmeow: %v", err)
	}
	defer container.Close()

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		log.Fatalf("carregar dispositivo: %v", err)
	}

	client := whatsmeow.NewClient(deviceStore, waLog.Stdout("Client", "INFO", true))
	app := &App{client: client, db: db, ctx: ctx, auth: newAuthState()}
	client.AddEventHandler(app.handleEvent)

	if client.Store.ID != nil {
		log.Printf("sessão encontrada: %s", client.Store.ID)
		if err := client.Connect(); err != nil {
			log.Printf("erro ao conectar com sessão salva: %v", err)
		}
	} else {
		go app.loginLoop()
	}

	srv := &http.Server{
		Addr:              "0.0.0.0:" + port(),
		Handler:           app.router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      10 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Lime disponível em http://127.0.0.1:%s", port())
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
	client.Disconnect()
}

func dataDir() string {
	if value := os.Getenv("DATA_DIR"); value != "" {
		return value
	}
	return "."
}

func port() string {
	if value := os.Getenv("PORT"); value != "" {
		return value
	}
	return "8787"
}

func webDir() string {
	if value := os.Getenv("WEB_DIR"); value != "" {
		return value
	}
	return "./web"
}
