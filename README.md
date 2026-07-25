# 🎭 Sentimatic

A sentiment analysis web app. Type text, get its vibe — powered by an OpenAI-compatible LLM.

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
- An OpenAI-compatible API endpoint with an API key (required)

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
| `OPENAI_API_KEY` | *(required)* | API key for the inference endpoint |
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

### Docker deployment

Prebuilt images are published to the GitHub Container Registry by the
[build workflow](.github/workflows/docker.yml) on every push to `main`:

```
ghcr.io/jeffallen/sentimatic:latest
```

Pull and run it (the app needs an API key, and stores its SQLite DB at
`/app/db.sqlite3` inside the container — mount a volume to persist it):

```bash
docker run -d --name sentimatic \
  -p 8000:8000 \
  -e OPENAI_API_KEY=sk-... \
  -e OPENAI_BASE_URL=https://your-endpoint.example.com/v1 \
  -e OPENAI_MODEL=gpt-4o-mini \
  -v sentimatic-data:/app \
  ghcr.io/jeffallen/sentimatic:latest
```

Or with an env file:

```bash
docker run -d --name sentimatic -p 8000:8000 \
  --env-file .env -v sentimatic-data:/app \
  ghcr.io/jeffallen/sentimatic:latest
```

The container listens on port 8000. Override the listen address by appending
flags, e.g. `... ghcr.io/jeffallen/sentimatic:latest -listen :3000`.

Specific versions are also tagged by branch name and commit SHA (e.g.
`ghcr.io/jeffallen/sentimatic:main` or `:sha-<shortsha>`).

If the image (or your repository) is private, authenticate first with a
[personal access token](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
that has `read:packages`:

```bash
echo $GITHUB_TOKEN | docker login ghcr.io -u <your-github-username> --password-stdin
```

### Build the image locally

```bash
docker build -t sentimatic .
docker run -d -p 8000:8000 -e OPENAI_API_KEY=sk-... sentimatic
```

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

Sends a chat completion request to an OpenAI-compatible endpoint with a system prompt that asks the LLM to return JSON with a sentiment label and explanation in the user's language. An API key is required — the server will not start without one.

The raw API request and response are stored per entry and viewable via the **API ↔** button (API key is always redacted to `****`).

## License

MIT
