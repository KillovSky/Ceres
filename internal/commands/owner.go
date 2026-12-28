package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"ceres/internal/iris"
)

// rawAPI dá acesso a todo o catálogo: !goapi <ação> {json}
func rawAPI(ctx context.Context, client *iris.Client, message iris.Message) error {
	name, raw, _ := strings.Cut(message.Arg, " ")
	params := iris.Params{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &params); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
	}
	data, err := client.API(ctx, name, params)
	if err != nil {
		return err
	}
	if name == "media" {
		return client.Reply(ctx, message, fmt.Sprintf("%d bytes", len(data)))
	}
	return client.Reply(ctx, message, truncate(string(data)))
}

// evaluate compila e executa um programa Go completo.
func evaluate(ctx context.Context, client *iris.Client, message iris.Message) error {
	if !client.Config.Allows("eval") {
		return errors.New("eval desativado (permissions.eval)")
	}
	file, err := os.CreateTemp("", "*.go")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(message.Arg)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	output, err := exec.CommandContext(ctx, "go", "run", file.Name()).CombinedOutput()
	if err != nil {
		output = fmt.Appendf(output, "\n%v", err)
	}
	return client.Reply(ctx, message, truncate("Saída:\n"+string(output)))
}
