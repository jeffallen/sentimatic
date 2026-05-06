# 🎭 Sentimatic

A sentiment analysis web app. Type text, get its vibe — powered by an OpenAI-compatible LLM (Qwen3 by default) with a keyword heuristic fallback.

**Features:**
- Classify text as positive, negative, neutral, mixed, or profane
- Profane entries are blurred with click-to-reveal
- French / English UI (defaults to French, remembers your choice)
- Sentiment explanations in the selected language
- View the raw API request/response for each analysis
- Last 10 entries displayed on the front page with emoji + colored badges
- SQLite storage with auto-migrations

## Screenshot

Light theme with emoji badges, language toggle, and API debug modal:

![Sentimatic](https://sentimatic.exe.xyz:8000/static/screenshot.png)

## Running

### Prerequisites

- Go 1.22+
- An OpenAI-compatible API endpoint (optional — falls back to keyword heuristics)

### Build & run

```bash
make build
./srv
```

The server listens on port 8000 by default. Override with `--listen :3000`.

### Configuration

Set environment variables (or put them in `~/.env` for systemd):

| Variable | Default | Description |
|---|---|---|
| `OPENAI_API_KEY` | *(empty — uses heuristic)* | API key for the inference endpoint |
| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | Base URL of the OpenAI-compatible API |
| `OPENAI_MODEL` | `gpt-4o-mini` | Model name to use |

Example `.env`:

```
OPENAI_API_KEY=sk-...
OPENAI_BASE_URL=https://your-endpoint.example.com/v1
OPENAI_MODEL=Qwen/Qwen3.6-27B-fp8
```

### systemd deployment

```bash
sudo cp srv.service /etc/systemd/system/srv.service
sudo systemctl daemon-reload
sudo systemctl enable --now srv
```

Restart after changes:

```bash
make build
sudo systemctl restart srv
```

Logs: `journalctl -u srv -f`

## Code layout

```
cmd/srv/          main package (binary entrypoint)
srv/
  server.go       HTTP handlers, routing, page data
  sentiment.go    LLM API client + heuristic fallback
  i18n.go         French/English translations
  templates/      Go HTML templates
  static/         CSS + JS
db/
  db.go           SQLite connection + migration runner
  migrations/     SQL migration files (001–003)
  queries/        sqlc query definitions
  dbgen/          generated Go code (sqlc)
```

## How sentiment analysis works

**With an API key:** Sends a chat completion request with a system prompt that asks the LLM to return JSON with a sentiment label and explanation in the user's language.

**Without an API key:** Falls back to keyword matching against curated word lists in English and French for positive, negative, and profane terms.

The raw API request and response are stored per entry and viewable via the **API ↔** button (API key is always redacted to `****`).

## License

MIT
