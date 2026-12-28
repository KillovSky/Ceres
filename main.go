// Ceres é um plugin em Go para a Iris.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"ceres/internal/commands"
	"ceres/internal/config"
	"ceres/internal/iris"
	"ceres/internal/update"
)

const workers = 4

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("settings/config.json")
	if err != nil {
		return err
	}
	client, err := iris.NewClient(cfg, "settings/endpoints.json")
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if interval := time.Duration(cfg.Updates.IntervalSeconds) * time.Second; interval > 0 {
		go update.Watch(ctx, interval)
	}

	queue := make(chan iris.Message, 256)
	var pool sync.WaitGroup
	for range workers {
		pool.Add(1)
		go func() {
			defer pool.Done()
			for message := range queue {
				commands.Dispatch(ctx, client, message)
			}
		}()
	}

	err = client.Listen(ctx, func(message iris.Message) {
		if message.FromMe && (!cfg.Commands.FromMe || strings.HasPrefix(message.Body, iris.ReplyMark)) {
			return
		}
		select {
		case queue <- message:
		default:
			slog.Warn("fila cheia, mensagem descartada", "id", message.ID)
		}
	})
	close(queue)
	pool.Wait()

	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
