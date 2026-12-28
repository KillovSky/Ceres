package iris

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var errClosed = errors.New("conexão encerrada pela Iris")

// Listen entrega cada mensagem recebida, reconectando com espera exponencial.
// Retorna apenas se o contexto for cancelado ou o login recusado.
func (c *Client) Listen(ctx context.Context, handle func(Message)) error {
	delay := time.Second
	for {
		err := c.stream(ctx, func(message Message) {
			delay = time.Second
			handle(message)
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrAuth) {
			return err
		}
		slog.Warn("sem conexão", "erro", err, "nova tentativa em", delay)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(delay*2, time.Minute)
	}
}

// stream mantém uma conexão Socket.IO (Engine.IO v4) até o primeiro erro.
func (c *Client) stream(ctx context.Context, handle func(Message)) error {
	// A Iris pode ter reiniciado desde a última conexão, então a sessão é renovada.
	session, err := c.login(ctx, c.currentSession())
	if err != nil {
		return err
	}
	address := strings.Replace(c.Config.Iris.URL, "http", "ws", 1) + "/socket.io/?EIO=4&transport=websocket"
	dialer := websocket.Dialer{TLSClientConfig: c.tls, HandshakeTimeout: 15 * time.Second, Proxy: http.ProxyFromEnvironment}
	conn, _, err := dialer.DialContext(ctx, address, http.Header{"Cookie": {"terminal_sid=" + session}})
	if err != nil {
		return err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	for {
		if err := conn.SetReadDeadline(time.Now().Add(90 * time.Second)); err != nil {
			return err
		}
		_, frame, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		reply, err := c.consume(string(frame), handle)
		if err != nil {
			return err
		}
		if reply != "" {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(reply)); err != nil {
				return err
			}
		}
	}
}

// consume trata um quadro e devolve a resposta do protocolo, se houver.
func (c *Client) consume(frame string, handle func(Message)) (string, error) {
	switch {
	case strings.HasPrefix(frame, "0"):
		return "40", nil
	case frame == "2":
		return "3", nil
	case strings.HasPrefix(frame, "40"):
		slog.Info("conectado à Iris")
	case strings.HasPrefix(frame, "41"), strings.HasPrefix(frame, "44"), strings.HasPrefix(frame, `42["error"`):
		return "", errClosed
	case strings.HasPrefix(frame, `42["whatsapp:message",`):
		var event []json.RawMessage
		if err := json.Unmarshal([]byte(frame[2:]), &event); err != nil || len(event) < 2 {
			slog.Warn("evento ilegível", "erro", err)
			return "", nil
		}
		message, err := parseMessage(event[1], c.Config)
		if err != nil {
			slog.Warn("mensagem ilegível", "erro", err)
			return "", nil
		}
		handle(message)
	}
	return "", nil
}
