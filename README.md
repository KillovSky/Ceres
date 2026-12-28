# Ceres

Plugin em Go para a [Iris](https://github.com/KillovSky/Iris) 2.0. Roda em um processo separado e usa os recursos da Iris pela rede: recebe as mensagens por Socket.IO e age pela API REST. Não é preciso alterar o código da Iris.

## Requisitos

- Go 1.22 ou superior.
- Iris 2.0 em execução, com o plugin `iris/terminal` ativo (porta HTTP 3000 por padrão).

## Instalação

1. Em `settings/config.json`, preencha `commands.owners` com o seu número (DDI e DDD, só dígitos).
2. Informe a senha da Iris (`secretKey`) pela variável `IRIS_PASSWORD`. Se o usuário não for `User`, defina também `IRIS_USERNAME`.
3. Instale e execute:

```bash
export IRIS_PASSWORD='sua-senha'
go mod download
go run .
```

Envie `!goping` em um chat para testar.

## Comandos

| Comando | O que faz |
|---|---|
| `!gomenu` | Lista os comandos |
| `!goping` | Reage e responde |
| `!goenv` | Mostra os dados da mensagem |
| `!gogrupo` | Resumo do grupo |
| `!goapi <ação> {json}` | Qualquer ação do catálogo (dono) |
| `!goeval <código>` | Executa código (dono, `permissions.eval`) |

Os comandos de dono exigem que o remetente esteja em `commands.owners`. Em grupos que usam LID, cadastre o número do LID (veja `senderId` em `!goenv`).

## Criando um comando

```go
// internal/commands/general.go
func hello(ctx context.Context, client *iris.Client, message iris.Message) error {
	return client.Reply(ctx, message, "Olá, "+message.SenderName+"!")
}

// em registry, no commands.go
"ola": {run: hello},
```

Qualquer recurso da Iris é uma chamada do catálogo:

```go
client.API(ctx, "presence", iris.Params{"chatId": message.ChatID, "presence": "composing"})
```

As ações, os campos de cada mensagem e as opções de configuração estão em [docs/PARAMETROS.md](docs/PARAMETROS.md). O funcionamento da conexão está em [docs/PROTOCOLO.md](docs/PROTOCOLO.md).

## Segurança

- Ações que alteram grupos, contas ou configuração ficam bloqueadas até `permissions.admin`.
- `permissions.exec` libera um shell **no servidor da Iris**; `permissions.eval` libera a execução de código na máquina do plugin. Ligue somente se precisar.
- Fora de `localhost`, use HTTPS.

## Estrutura

```
main.go              ponto de entrada, fila e encerramento
internal/config/     configuração
internal/iris/       cliente REST, eventos Socket.IO e mensagem
internal/commands/   registro e comandos
internal/update/     checagem de versão
settings/            configuração e catálogo de ações
docs/                referência
```

## Licença

MIT. Veja [LICENSE](LICENSE).
