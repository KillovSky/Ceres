package iris

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"ceres/internal/config"
)

// Key identifica uma mensagem no WhatsApp.
type Key struct {
	RemoteJID string `json:"remoteJid"`
	ID        string `json:"id"`
	FromMe    bool   `json:"fromMe"`
}

// Quoted é a mensagem respondida.
type Quoted struct {
	ID         string `json:"id"`
	SenderID   string `json:"senderId"`
	SenderName string `json:"senderName"`
	Body       string `json:"body"`
	MediaType  string `json:"mediaType"`
}

// Message reúne o evento da Iris e os campos de comando calculados aqui.
type Message struct {
	ID            string   `json:"id"`
	ChatID        string   `json:"chatId"`
	ChatName      string   `json:"chatName"`
	IsGroup       bool     `json:"isGroup"`
	SenderID      string   `json:"senderId"`
	SenderName    string   `json:"senderName"`
	Body          string   `json:"body"`
	MediaType     string   `json:"mediaType"`
	Timestamp     float64  `json:"timestamp"`
	FromMe        bool     `json:"fromMe"`
	HasMedia      bool     `json:"hasMedia"`
	MediaMime     string   `json:"mediaMime,omitempty"`
	MediaFilename string   `json:"mediaFilename,omitempty"`
	QuotedMsg     *Quoted  `json:"quotedMsg,omitempty"`
	Mentions      []string `json:"mentions,omitempty"`
	Key           Key      `json:"key"`

	IsCmd   bool     `json:"isCmd"`
	Prefix  string   `json:"prefix"`
	Command string   `json:"command"`
	Arg     string   `json:"arg"`
	Args    []string `json:"args"`
	IsOwner bool     `json:"isOwner"`
}

func parseMessage(data []byte, cfg *config.Config) (Message, error) {
	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		return message, err
	}
	for _, prefix := range cfg.Commands.Prefixes {
		rest, found := strings.CutPrefix(message.Body, prefix)
		if prefix == "" || !found {
			continue
		}
		rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
		name, arg := rest, ""
		if i := strings.IndexFunc(rest, unicode.IsSpace); i >= 0 {
			name, arg = rest[:i], strings.TrimLeftFunc(rest[i:], unicode.IsSpace)
		}
		message.Prefix, message.Command, message.Arg = prefix, strings.ToLower(name), arg
		break
	}
	message.IsCmd = message.Command != ""
	message.Args = strings.Fields(message.Arg)
	message.IsOwner = slices.ContainsFunc(cfg.Commands.Owners, func(owner string) bool {
		return number(owner) == number(message.SenderID)
	})
	return message, nil
}

func number(jid string) string {
	jid, _, _ = strings.Cut(jid, "@")
	jid, _, _ = strings.Cut(jid, ":")
	return jid
}
