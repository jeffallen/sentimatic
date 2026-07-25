package srv

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"math/rand"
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

type Server struct {
	DB        *sql.DB
	Queries   *dbgen.Queries
	Hostname  string
	APIKey    string
	BaseURL   string
	Model     string
	templates *template.Template
}

type entryView struct {
	ID             int64
	Text           string
	Sentiment      string
	SentimentLabel string
	IsProfane      bool
	TimeAgo        string
	BadgeClass     string
	Emoji          string
	HasDebug       bool
}

type pageData struct {
	Hostname  string
	Entries   []entryView
	Error     string
	Lang      Lang
	OtherLang string
}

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
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}
	slog.Info("using OpenAI-compatible API", "base_url", baseURL, "model", model)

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

func langFromRequest(r *http.Request) string {
	if c, err := r.Cookie("lang"); err == nil {
		if c.Value == "en" || c.Value == "fr" {
			return c.Value
		}
	}
	return "fr" // default
}

func (s *Server) HandleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// MISFEATURE (intentional, for a student exercise): roughly 1 in 10
	// front-page requests incur ~50ms of added latency. This is meant to be
	// discovered via black-box latency measurements, not code inspection.
	if rand.Intn(10) == 0 {
		time.Sleep(50 * time.Millisecond)
	}

	l := getLang(langFromRequest(r))

	recent, err := s.Queries.RecentSentiments(r.Context())
	if err != nil {
		slog.Warn("fetch recent sentiments", "error", err)
		recent = []dbgen.Sentiment{}
	}

	entries := make([]entryView, 0, len(recent))
	for _, sent := range recent {
		// Extract the label (the part before ":") for badge classification
		labelPart := strings.ToLower(sent.Sentiment)
		if idx := strings.Index(labelPart, ":"); idx > 0 {
			labelPart = strings.TrimSpace(labelPart[:idx])
		}

		badge := "neutral"
		switch {
		case strings.HasPrefix(labelPart, "positive"):
			badge = "positive"
		case strings.HasPrefix(labelPart, "negative"):
			badge = "negative"
		case strings.HasPrefix(labelPart, "mixed"):
			badge = "mixed"
		case strings.HasPrefix(labelPart, "profane"):
			badge = "profane"
		}

		d := time.Since(sent.CreatedAt)
		var ta string
		switch {
		case d < time.Minute:
			ta = l.JustNow
		case d < time.Hour:
			ta = localTimeAgo(l, d.Minutes(), "min")
		case d < 24*time.Hour:
			ta = localTimeAgo(l, d.Hours(), "hour")
		default:
			ta = localTimeAgo(l, d.Hours()/24, "day")
		}

		emoji := "😐"
		switch badge {
		case "positive":
			emoji = "😊"
		case "negative":
			emoji = "😞"
		case "mixed":
			emoji = "🤔"
		case "profane":
			emoji = "🤬"
		}

		entries = append(entries, entryView{
			ID:             sent.ID,
			Text:           sent.InputText,
			Sentiment:      sent.Sentiment,
			SentimentLabel: localSentimentLabel(l, badge),
			IsProfane:      sent.IsProfane != 0,
			TimeAgo:        ta,
			BadgeClass:     badge,
			Emoji:          emoji,
			HasDebug:       sent.ApiRequest != "",
		})
	}

	otherLang := "en"
	if l.Code == "en" {
		otherLang = "fr"
	}

	data := pageData{
		Hostname:  s.Hostname,
		Entries:   entries,
		Error:     r.URL.Query().Get("error"),
		Lang:      l,
		OtherLang: strings.ToUpper(otherLang),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, "welcome.html", data); err != nil {
		slog.Warn("render template", "error", err)
		http.Error(w, "Internal Server Error", 500)
	}
}

func (s *Server) HandleSetLang(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if lang != "en" && lang != "fr" {
		lang = "fr"
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "lang",
		Value:    lang,
		Path:     "/",
		MaxAge:   365 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	l := getLang(langFromRequest(r))

	text := strings.TrimSpace(r.FormValue("text"))
	if text == "" {
		http.Redirect(w, r, "/?error="+strings.ReplaceAll(l.ErrorEmpty, " ", "+"), http.StatusSeeOther)
		return
	}
	if len(text) > 2000 {
		http.Redirect(w, r, "/?error="+strings.ReplaceAll(l.ErrorTooLong, " ", "+"), http.StatusSeeOther)
		return
	}

	result, err := AnalyzeSentiment(r.Context(), text, s.BaseURL, s.APIKey, s.Model, l.Code)
	if err != nil {
		slog.Warn("analyze sentiment", "error", err)
		http.Redirect(w, r, "/?error="+strings.ReplaceAll(l.ErrorFailed, " ", "+"), http.StatusSeeOther)
		return
	}

	var profaneInt int64
	if result.IsProfane {
		profaneInt = 1
	}

	_, err = s.Queries.InsertSentiment(r.Context(), dbgen.InsertSentimentParams{
		InputText:   text,
		Sentiment:   result.Sentiment,
		IsProfane:   profaneInt,
		ApiRequest:  result.APIRequest,
		ApiResponse: result.APIResponse,
		CreatedAt:   time.Now(),
	})
	if err != nil {
		slog.Warn("insert sentiment", "error", err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) HandleAPIDebug(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)
	if id == 0 {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	sent, err := s.Queries.GetSentiment(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"request":  sent.ApiRequest,
		"response": sent.ApiResponse,
	})
}

func (s *Server) Serve(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.HandleRoot)
	mux.HandleFunc("/analyze", s.HandleAnalyze)
	mux.HandleFunc("/set-lang", s.HandleSetLang)
	mux.HandleFunc("/api-debug", s.HandleAPIDebug)
	mux.Handle("/static/", http.FileServer(http.FS(staticFS)))
	slog.Info("starting server", "addr", addr)
	return http.ListenAndServe(addr, mux)
}
