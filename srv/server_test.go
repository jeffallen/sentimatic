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

// newTestServer builds a Server wired to a mock OpenAI-compatible endpoint so
// tests never touch the network. The mock always classifies text as positive.
func newTestServer(t *testing.T) *Server {
	t.Helper()

	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"sentiment\":\"positive\",\"explanation\":\"test\"}"}}]}`))
	}))
	t.Cleanup(mock.Close)

	// New() reads configuration from the environment.
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("OPENAI_BASE_URL", mock.URL)
	t.Setenv("OPENAI_MODEL", "test-model")

	tempDB := filepath.Join(t.TempDir(), "test_server.sqlite3")
	t.Cleanup(func() { os.Remove(tempDB) })

	server, err := New(tempDB, "test-hostname")
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}
	return server
}

func TestServerSetupAndHandlers(t *testing.T) {
	server := newTestServer(t)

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

		// Verify the entry shows up on the front page.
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
