// Package iris fala com a Iris: REST autenticado e eventos Socket.IO.
package iris

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"ceres/internal/config"
)

// ErrAuth indica credenciais recusadas. Repetir a tentativa faz a Iris bloquear o IP.
var ErrAuth = errors.New("login recusado pela Iris")

// Params são os parâmetros de uma ação, conforme docs/PARAMETROS.md.
type Params map[string]any

type action struct {
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Permission string   `json:"permission"`
	Required   []string `json:"required"`
}

type Client struct {
	Config  *config.Config
	actions map[string]action
	http    *http.Client
	tls     *tls.Config

	mu      sync.Mutex
	session string
}

func NewClient(cfg *config.Config, catalog string) (*Client, error) {
	data, err := os.ReadFile(catalog)
	if err != nil {
		return nil, err
	}
	client := &Client{Config: cfg, tls: &tls.Config{InsecureSkipVerify: !cfg.Iris.VerifyTLS}}
	if err := json.Unmarshal(data, &client.actions); err != nil {
		return nil, fmt.Errorf("%s: %w", catalog, err)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = client.tls
	client.http = &http.Client{
		Timeout:       time.Minute,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return client, nil
}

// API executa uma ação do catálogo e devolve o corpo da resposta (binário em "media").
func (c *Client) API(ctx context.Context, name string, params Params) ([]byte, error) {
	method, path, body, err := c.prepare(name, params)
	if err != nil {
		return nil, err
	}
	session := c.currentSession()
	if session == "" {
		if session, err = c.login(ctx, ""); err != nil {
			return nil, err
		}
	}
	status, data, err := c.send(ctx, method, path, session, body)
	if err == nil && status == http.StatusUnauthorized {
		if session, err = c.login(ctx, session); err != nil {
			return nil, err
		}
		status, data, err = c.send(ctx, method, path, session, body)
	}
	if err != nil {
		return nil, err
	}
	if status >= http.StatusMultipleChoices {
		return data, fmt.Errorf("%s: HTTP %d %.300s", name, status, data)
	}
	return data, nil
}

// ReplyMark é um caractere invisível que impede um parceiro de reagir a respostas.
const ReplyMark = "\u200b"

// Reply responde citando a mensagem.
func (c *Client) Reply(ctx context.Context, message Message, text string) error {
	_, err := c.API(ctx, "send", Params{
		"chatId":            message.ChatID,
		"text":              ReplyMark + text,
		"quotedMsgKey":      message.Key,
		"quotedBody":        message.Body,
		"senderParticipant": message.SenderID,
	})
	return err
}

func (c *Client) prepare(name string, params Params) (method, path string, body []byte, err error) {
	spec, ok := c.actions[name]
	if !ok {
		return "", "", nil, fmt.Errorf("ação desconhecida: %s", name)
	}
	if spec.Permission != "" && !c.Config.Allows(spec.Permission) {
		return "", "", nil, fmt.Errorf("'%s' exige permissions.%s no config.json", name, spec.Permission)
	}
	rest := Params{}
	for key, value := range params {
		if value != nil {
			rest[key] = value
		}
	}
	for _, key := range spec.Required {
		if _, ok := rest[key]; !ok {
			return "", "", nil, fmt.Errorf("'%s' exige: %s", name, key)
		}
	}

	path = spec.Path
	for key, value := range rest {
		if mark := "{" + key + "}"; strings.Contains(path, mark) {
			path = strings.ReplaceAll(path, mark, url.PathEscape(format(value)))
			delete(rest, key)
		}
	}

	if spec.Method != http.MethodGet && spec.Method != http.MethodDelete {
		body, err = json.Marshal(rest)
		return spec.Method, path, body, err
	}
	query := url.Values{}
	for key, value := range rest {
		query.Set(key, format(value))
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return spec.Method, path, nil, nil
}

// format evita notação científica em números vindos de JSON.
func format(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

func (c *Client) send(ctx context.Context, method, path, session string, body []byte) (int, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.Config.Iris.URL+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if session != "" {
		request.Header.Set("Authorization", "Bearer "+session)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	return response.StatusCode, data, err
}

func (c *Client) currentSession() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session
}

// login renova a sessão, a menos que outra goroutine já tenha substituído `stale`.
func (c *Client) login(ctx context.Context, stale string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != "" && c.session != stale {
		return c.session, nil
	}
	credentials := c.Config.Iris
	if credentials.Password == "" {
		return "", fmt.Errorf("%w: defina IRIS_PASSWORD ou iris.password", ErrAuth)
	}
	body, err := json.Marshal(map[string]string{"username": credentials.Username, "password": credentials.Password})
	if err != nil {
		return "", err
	}
	status, data, err := c.send(ctx, http.MethodPost, "/login", "", body)
	if err != nil {
		return "", err
	}
	if status == http.StatusUnauthorized {
		return "", fmt.Errorf("%w: %s", ErrAuth, data)
	}
	var response struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(data, &response); err != nil || response.SessionID == "" {
		return "", fmt.Errorf("resposta de login inválida (HTTP %d)", status)
	}
	c.session = response.SessionID
	return c.session, nil
}
