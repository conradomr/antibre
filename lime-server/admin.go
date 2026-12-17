package main

import (
	_ "embed"
	"net/http"
)

//go:embed admin.html
var adminHTML []byte

// handleAdmin serve a página administrativa: login, pareamento do WhatsApp
// (QR) e gerenciamento de usuários.
func (a *App) handleAdmin(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(adminHTML)
}
