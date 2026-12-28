package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"ceres/internal/iris"
)

func menu(ctx context.Context, client *iris.Client, message iris.Message) error {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, message.Prefix+name)
	}
	slices.Sort(names)
	return client.Reply(ctx, message, "Comandos Ceres:\n"+strings.Join(names, "\n"))
}

func ping(ctx context.Context, client *iris.Client, message iris.Message) error {
	_, err := client.API(ctx, "react", iris.Params{
		"chatId":    message.ChatID,
		"msgId":     message.ID,
		"emoji":     "🏓",
		"remoteJid": message.Key.RemoteJID,
		"senderId":  message.SenderID,
	})
	if err != nil {
		return err
	}
	return client.Reply(ctx, message, "Pong! (Go)")
}

func showEnv(ctx context.Context, client *iris.Client, message iris.Message) error {
	data, err := json.MarshalIndent(message, "", "  ")
	if err != nil {
		return err
	}
	return client.Reply(ctx, message, truncate(string(data)))
}

func groupInfo(ctx context.Context, client *iris.Client, message iris.Message) error {
	if !message.IsGroup {
		return client.Reply(ctx, message, "Use em um grupo.")
	}
	data, err := client.API(ctx, "group", iris.Params{"chatId": message.ChatID})
	if err != nil {
		return err
	}
	var response struct {
		Group struct {
			Name        string `json:"name"`
			Prefix      string `json:"prefix"`
			MemberCount int    `json:"memberCount"`
		} `json:"group"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}
	group := response.Group
	return client.Reply(ctx, message, fmt.Sprintf("%s: %d membros, prefixo %s", group.Name, group.MemberCount, group.Prefix))
}
