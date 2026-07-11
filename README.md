# GoPrices

Bot de Discord pra monitorar precos de produtos em e-commerce. Funciona com slash commands, gera grafico de historico de preco e manda alerta quando o preco cai.

## Funcionalidades

- `/monitorar <link>` — comeca a monitorar um produto
- `/historico <link>` — mostra grafico de historico de preco
- `/parar <link>` — para de monitorar
- `/listar` — lista todos os produtos que voce esta monitorando
- `/alerta <link> <preco>` — avisa quando o preco chegar no valor desejado
- `/desligar-alerta <link>` — desativa o alerta
- `/comparar <link1> <link2>` — compara o preco de dois produtos
- `/stats <link>` — mostra estatisticas (menor/maior preco, qtd de registros, etc)

## Como usar

1. Cria um arquivo `.env` com seu token do Discord:

```
DISCORD_TOKEN=seu_token_aqui
DB_PATH=goprices.db
```

2. Roda o bot:

```bash
go run cmd/bot/main.go
```

3. Adiciona o bot no seu servidor do Discord e usa os comandos.

### Com Docker

```bash
docker compose up -d
```

O banco de dados fica em `./data/` pra persistir entre as vezes que o container reinicia.

## Stack

- **Go** — linguagem principal
- **discordgo** — integração com a API do Discord
- **colly** — web scraping (funciona com Amazon por enquanto)
- **SQLite** (via modernc/sqlite) — banco de dados local
- **go-chart** — gera os graficos de preco em PNG

## Estrutura do projeto

```
cmd/bot/        -> ponto de entrada
internal/
  bot/          -> handlers dos comandos do Discord
  chart/        -> geração de graficos
  config/       -> leitura do .env
  database/     -> queries e models do SQLite
  scheduler/    -> monitoramento automatico em background
  scraper/      -> raspagem de precos nos sites
```

## TODO

- [ ] suporte pra Mercado Livre
- [ ] suporte pra Magazine Luiza
- [ ] comando pra ver ranking de melhora de preco
- [ ] embed do Discord em vez de mensagem simples

## Licença

MIT
