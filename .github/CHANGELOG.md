### v2.0.0

- `config.json` salvo com BOM por editores do Windows passa a ser aceito.

Compatibilidade com a Iris 2.0. A versão anterior não conecta nela.

#### Mudanças incompatíveis
- Conexão por login e sessão, com eventos via Socket.IO e ações pela API REST. `/messages` e `/send` deixam de ser usados.
- `config.json` mudou de formato e agora fica em `settings/`.
- Os campos `reply`, `printerMessage` e `startlog` não existem mais; para citar, use `key`.
- Removidos: os pacotes `Functions/Config` e `Functions/Kill` e o módulo de cores, substituído por `log/slog`.
- Comandos de exemplo ganharam o prefixo `go` para que vários parceiros respondam no mesmo chat.

#### Novidades
- Catálogo com todas as ações da Iris (`settings/endpoints.json`) e permissões `admin`, `exec` e `eval`.
- Reconexão com espera exponencial; login recusado encerra o processo para não bloquear o IP.
- Mensagens do próprio bot são ignoradas, evitando laços de resposta.
- Código reorganizado por responsabilidade e documentação em `docs/`.

### v1.0.0

- **Lançamento Inicial**: Primeira versão beta do Projeto Ceres.
- **Notas Importantes**: Esta versão é uma beta global.
- **Funcionalidade**: Esta versão fornece uma base inicial. Funcionalidades avançadas, suporte a mais idiomas, melhorias e personalizações adicionais serão implementadas em futuras atualizações.

## Detalhes

1. **Lançamento**
   - Esta é a versão inicial beta do Projeto Ceres! Ela inclui os recursos essenciais para iniciar a integração do Golang com o Projeto Íris, mas ainda não possui comandos úteis.

2. **Documentação e Suporte**
   - A documentação completa será transferida para uma wiki própria do Ceres em breve. Fique atento às atualizações na GitHub e nas redes sociais para acessar informações mais detalhadas e exemplos de uso.