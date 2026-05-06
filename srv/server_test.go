package srv

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServerSetupAndHandlers(t *testing.T) {
	tempDB := filepath.Join(t.TempDir(), "test_server.sqlite3")
	t.Cleanup(func() { os.Remove(tempDB) })

	server, err := New(tempDB, "test-hostname")
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}
	if err := server.loadTemplates(); err != nil {
		t.Fatalf("failed to load templates: %v", err)
	}

	t.Run("root endpoint shows page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()

		server.HandleRoot(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		body := w.Body.String()
		if !strings.Contains(body, "test-hostname") {
			t.Errorf("expected page to show hostname")
		}
		if !strings.Contains(body, "Sentimatic") {
			t.Errorf("expected page to contain Sentimatic title")
		}
	})

	t.Run("analyze endpoint stores sentiment", func(t *testing.T) {
		form := url.Values{}
		form.Set("text", "I love this amazing day")

		req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()

		server.HandleAnalyze(w, req)

		if w.Code != http.StatusSeeOther {
			t.Errorf("expected redirect 303, got %d", w.Code)
		}

		// Check the entry shows up on the front page
		req2 := httptest.NewRequest(http.MethodGet, "/", nil)
		w2 := httptest.NewRecorder()
		server.HandleRoot(w2, req2)

		body := w2.Body.String()
		if !strings.Contains(body, "I love this amazing day") {
			t.Errorf("expected page to contain analyzed text")
		}
		if !strings.Contains(body, "positive") {
			t.Errorf("expected page to contain positive sentiment")
		}
	})

	t.Run("analyze empty text redirects", func(t *testing.T) {
		form := url.Values{}
		form.Set("text", "")

		req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()

		server.HandleAnalyze(w, req)

		if w.Code != http.StatusSeeOther {
			t.Errorf("expected redirect 303, got %d", w.Code)
		}
	})
}

func TestMainDomainFromHost(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"example.exe.cloud:8080", "exe.cloud:8080"},
		{"example.exe.dev", "exe.dev"},
		{"example.exe.cloud", "exe.cloud"},
	}
	for _, tt := range tests {
		result := mainDomainFromHost(tt.input)
		if result != tt.expected {
			t.Errorf("mainDomainFromHost(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestAnalyzeWithHeuristic(t *testing.T) {
	tests := []struct {
		text      string
		sentiment string
		profane   bool
	}{
		{"I love this", "positive", false},
		{"I hate this", "negative", false},
		{"I love and hate this", "mixed", false},
		{"The sky is blue", "neutral", false},
		{"What the fuck", "profane", true},
	}
	for _, tt := range tests {
		sentiment, profane, err := analyzeWithHeuristic(tt.text)
		if err != nil {
			t.Errorf("unexpected error for %q: %v", tt.text, err)
		}
		if sentiment != tt.sentiment {
			t.Errorf("analyzeWithHeuristic(%q) sentiment = %q, want %q", tt.text, sentiment, tt.sentiment)
		}
		if profane != tt.profane {
			t.Errorf("analyzeWithHeuristic(%q) profane = %v, want %v", tt.text, profane, tt.profane)
		}
	}
}
