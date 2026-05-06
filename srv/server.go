package srv

import (
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"srv.exe.dev/db"
	"srv.exe.dev/db/dbgen"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

// Server holds application state.
type Server struct {
	DB        *sql.DB
	Queries   *dbgen.Queries
	Hostname  string
	APIKey    string
	BaseURL   string
	Model     string
	templates *template.Template
}

type pageData struct {
	Hostname string
	Entries  []dbgen.Sentiment
}

// mainDomainFromHost extracts the main domain from a hostname.
func mainDomainFromHost(host string) string {
	parts := strings.SplitN(host, ".", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return host
}

// New creates a new Server instance, opening the database and running migrations.
func New(dbPath, hostname string) (*Server, error) {
	sqlDB, err := db.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.RunMigrations(sqlDB); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	if apiKey == "" {
		slog.Warn("OPENAI_API_KEY not set — using local heuristic fallback")
	} else {
		slog.Info("using OpenAI-compatible API", "base_url", baseURL, "model", model)
	}

	tmpl, err := template.ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	return &Server{
		DB:        sqlDB,
		Queries:   dbgen.New(sqlDB),
		Hostname:  hostname,
		APIKey:    apiKey,
		BaseURL:   baseURL,
		Model:     model,
		templates: tmpl,
	}, nil
}

// HandleRoot renders the front page with recent sentiment entries.
func (s *Server) HandleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	entries, err := s.Queries.RecentSentiments(r.Context())
	if err != nil {
		slog.Warn("fetch recent sentiments", "error", err)
		entries = []dbgen.Sentiment{}
	}

	data := pageData{
		Hostname: s.Hostname,
		Entries:  entries,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, "welcome.html", data); err != nil {
		slog.Warn("render template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// HandleAnalyze receives text via POST, analyses its sentiment, stores it,
// and redirects back to the front page.
func (s *Server) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(r.FormValue("text"))
	if text == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	sentiment, isProfane, err := AnalyzeSentiment(r.Context(), text, s.BaseURL, s.APIKey, s.Model)
	if err != nil {
		slog.Warn("analyze sentiment", "error", err)
		sentiment = "error"
		isProfane = false
	}

	var profaneInt int64
	if isProfane {
		profaneInt = 1
	}

	_, err = s.Queries.InsertSentiment(r.Context(), dbgen.InsertSentimentParams{
		InputText: text,
		Sentiment: sentiment,
		IsProfane: profaneInt,
		CreatedAt: time.Now(),
	})
	if err != nil {
		slog.Warn("insert sentiment", "error", err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Serve starts the HTTP server on the given address.
func (s *Server) Serve(addr string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.HandleRoot)
	mux.HandleFunc("/analyze", s.HandleAnalyze)

	// Static files embedded under "static/" prefix.
	mux.Handle("/static/", http.FileServer(http.FS(staticFS)))

	slog.Info("starting server", "addr", addr)
	return http.ListenAndServe(addr, mux)
}
