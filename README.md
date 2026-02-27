# Conzero 🤖

Fast AI Agent Platform (OpenClaw alternative)

## Quick Start

```bash
# Build
go build -o conzero ./cmd/conzero

# Run
./conzero

# API Test
curl http://localhost:8080/health
```

## API Endpoints

- `GET /health` - Health check
- `POST /agent/run` - Run agent task
- `GET /agent/status/{task_id}` - Get task status

## Tech Stack

- **Language**: Go
- **Server**: net/http
- **AI**: OpenAI, Anthropic ready

## Roadmap

- [ ] WebSocket support
- [ ] Multiple AI providers
- [ ] Telegram bot integration
- [ ] Agent memory system
- [ ] CLI tool

## License

MIT
