// Package commands registra e despacha os comandos da Ceres.
package commands

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"ceres/internal/iris"
)

type handler func(context.Context, *iris.Client, iris.Message) error

type command struct {
	run       func(context.Context, *iris.Client, iris.Message) error
	ownerOnly bool
}

// registry lista todos os comandos. O menu é preenchido em init para evitar um ciclo de inicialização.
var registry = map[string]command{
	"goping":  {run: ping},
	"goenv":   {run: showEnv},
	"gogrupo": {run: groupInfo},
	"goapi":   {run: rawAPI, ownerOnly: true},
	"goeval":  {run: evaluate, ownerOnly: true},
}

func init() { registry["gomenu"] = command{run: menu} }

var triggers = []string{"go test 123 +@", "gotest123+@"}

// Dispatch executa o comando correspondente à mensagem, se houver.
func Dispatch(ctx context.Context, client *iris.Client, message iris.Message) {
	if err := dispatch(ctx, client, message); err != nil {
		slog.Error("falha ao responder", "erro", err, "comando", message.Command)
	}
}

func dispatch(ctx context.Context, client *iris.Client, message iris.Message) error {
	body := strings.ToLower(message.Body)
	if slices.ContainsFunc(triggers, func(trigger string) bool { return strings.Contains(body, trigger) }) {
		return client.Reply(ctx, message, "✔️ OK!")
	}
	if !message.IsCmd {
		return nil
	}
	entry, ok := registry[message.Command]
	switch {
	case !ok && client.Config.Commands.UnknownReply:
		return client.Reply(ctx, message, "Esse comando não existe ainda!")
	case !ok, entry.ownerOnly && !message.IsOwner:
		return nil
	}
	if err := entry.run(ctx, client, message); err != nil {
		return client.Reply(ctx, message, truncate("❌ "+err.Error()))
	}
	return nil
}

// truncate respeita um tamanho confortável de mensagem sem cortar caracteres ao meio.
func truncate(text string) string {
	const limit = 3500
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit])
	}
	return text
}
