package main

import "sync"

// qrEvent é o estado do pareamento entregue ao messenger.
type qrEvent struct {
	Type string `json:"type"` // qr | timeout | paired | error | connected | disconnected
	Code string `json:"code,omitempty"`
}

// qrHub guarda o código atual e distribui eventos para todas as abas
// conectadas, para várias pessoas acompanharem o mesmo pareamento.
type qrHub struct {
	mu   sync.Mutex
	code string
	subs map[chan qrEvent]struct{}
}

func newQRHub() *qrHub {
	return &qrHub{subs: make(map[chan qrEvent]struct{})}
}

// setCode atualiza o código atual e avisa os assinantes ("" = limpo).
func (h *qrHub) setCode(code string) {
	h.publish(qrEvent{Type: "qr", Code: code})
}

// publish envia um evento a todos os assinantes sem bloquear.
func (h *qrHub) publish(event qrEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if event.Type == "qr" {
		h.code = event.Code
	} else {
		// timeout/paired/error invalidam o código mostrado até aqui.
		h.code = ""
	}
	for ch := range h.subs {
		select {
		case ch <- event:
		default: // assinante lento: descarta em vez de segurar o loginLoop
		}
	}
}

func (h *qrHub) current() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.code
}

// subscribe registra um canal que começa já com o código atual, se houver.
func (h *qrHub) subscribe() (<-chan qrEvent, func()) {
	ch := make(chan qrEvent, 8)

	h.mu.Lock()
	h.subs[ch] = struct{}{}
	if h.code != "" {
		ch <- qrEvent{Type: "qr", Code: h.code}
	}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}
