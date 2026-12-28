// Package update avisa quando há outra versão publicada.
package update

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
)

const remoteURL = "https://raw.githubusercontent.com/KillovSky/Ceres/main/package.json"

type release struct {
	Version  string `json:"version"`
	Date     string `json:"build_date"`
	Name     string `json:"build_name"`
	Homepage string `json:"homepage"`
}

// Watch verifica a versão a cada intervalo, até o contexto ser cancelado.
func Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := check(ctx); err != nil {
			slog.Warn("não foi possível verificar a versão", "erro", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func check(ctx context.Context) error {
	data, err := os.ReadFile("package.json")
	if err != nil {
		return err
	}
	var local, remote release
	if err := json.Unmarshal(data, &local); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, remoteURL, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if err := json.NewDecoder(response.Body).Decode(&remote); err != nil {
		return err
	}
	if remote.Version != local.Version || remote.Date != local.Date || remote.Name != local.Name {
		slog.Info("versão publicada", "versão", remote.Version, "nome", remote.Name, "url", remote.Homepage)
	}
	return nil
}
