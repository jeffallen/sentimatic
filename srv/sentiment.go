package srv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ChatCompletionRequest is the request body for the chat completions API.
type ChatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message represents a single message in a chat completion.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse is the response from the chat completions API.
type ChatCompletionResponse struct {
	Choices []Choice `json:"choices"`
}

// Choice is a single choice in a chat completion response.
type Choice struct {
	Message Message `json:"message"`
}

// SentimentResult is the parsed JSON output from the LLM.
type SentimentResult struct {
	Sentiment   string `json:"sentiment"`
	Explanation string `json:"explanation"`
}

func sentimentSystemPrompt(langCode string) string {
	langInstruction := "Write the explanation in English."
	if langCode == "fr" {
		langInstruction = "Write the explanation in French."
	}
	return fmt.Sprintf(`You are a sentiment analyzer. Analyze the sentiment of the user's text and respond with ONLY a JSON object in this exact format:
{"sentiment": "positive|negative|neutral|mixed|profane", "explanation": "brief reason"}

The sentiment label MUST be one of the English words: positive, negative, neutral, mixed, profane.
Use "profane" if the text contains profanity, vulgar language, or offensive content. Otherwise classify as positive, negative, neutral, or mixed.
%s`, langInstruction)
}

// AnalyzeSentiment classifies the sentiment of text via an OpenAI-compatible API.
// When no API key is provided it falls back to a keyword-based heuristic.
func AnalyzeSentiment(ctx context.Context, text, apiURL, apiKey, model, langCode string) (sentiment string, isProfane bool, err error) {
	if apiKey == "" {
		return analyzeWithHeuristic(text, langCode)
	}

	reqBody := ChatCompletionRequest{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: sentimentSystemPrompt(langCode)},
			{Role: "user", Content: text},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", false, fmt.Errorf("marshal request: %w", err)
	}

	endpoint := strings.TrimRight(apiURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", false, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// Fallback on network error.
		return analyzeWithHeuristic(text, langCode)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", false, fmt.Errorf("API status %d: %s", resp.StatusCode, string(body))
	}

	var completionResp ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&completionResp); err != nil {
		return "", false, fmt.Errorf("decode response: %w", err)
	}
	if len(completionResp.Choices) == 0 {
		return "", false, fmt.Errorf("no choices in response")
	}

	content := strings.TrimSpace(completionResp.Choices[0].Message.Content)
	// Strip <think>...</think> blocks (Qwen3, DeepSeek and similar reasoning models).
	if idx := strings.Index(content, "</think>"); idx >= 0 {
		content = strings.TrimSpace(content[idx+len("</think>"):])
	}
	// Strip markdown code fences if present.
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var result SentimentResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		// Best-effort extraction when the model doesn't return valid JSON.
		lower := strings.ToLower(content)
		switch {
		case strings.Contains(lower, "profane"):
			return "profane", true, nil
		case strings.Contains(lower, "positive"):
			return "positive", false, nil
		case strings.Contains(lower, "negative"):
			return "negative", false, nil
		case strings.Contains(lower, "mixed"):
			return "mixed", false, nil
		default:
			return "neutral", false, nil
		}
	}

	sentiment = strings.ToLower(result.Sentiment)
	isProfane = sentiment == "profane"
	if result.Explanation != "" {
		sentiment = sentiment + ": " + result.Explanation
	}
	return sentiment, isProfane, nil
}

var heuristicExplanations = map[string]map[string]string{
	"profane": {
		"en": "contains inappropriate language",
		"fr": "contient du langage inappropri\u00e9",
	},
	"positive": {
		"en": "detected upbeat language",
		"fr": "langage positif d\u00e9tect\u00e9",
	},
	"negative": {
		"en": "detected downbeat language",
		"fr": "langage n\u00e9gatif d\u00e9tect\u00e9",
	},
	"mixed": {
		"en": "contains both positive and negative signals",
		"fr": "contient des signaux positifs et n\u00e9gatifs",
	},
	"neutral": {
		"en": "no strong sentiment detected",
		"fr": "aucun sentiment fort d\u00e9tect\u00e9",
	},
}

func heuristicResult(label, langCode string) string {
	expl := heuristicExplanations[label]["en"]
	if e, ok := heuristicExplanations[label][langCode]; ok {
		expl = e
	}
	return label + ": " + expl
}

// analyzeWithHeuristic performs simple keyword-based sentiment analysis.
func analyzeWithHeuristic(text, langCode string) (string, bool, error) {
	lower := strings.ToLower(text)

	profaneWords := []string{
		"fuck", "shit", "damn", "ass", "bitch", "bastard", "crap",
		"piss", "dick", "cock", "pussy", "slut", "whore", "fag",
		"merde", "putain", "bordel", "connard", "salaud", "enculer",
	}
	for _, w := range profaneWords {
		if strings.Contains(lower, w) {
			return heuristicResult("profane", langCode), true, nil
		}
	}

	positiveWords := []string{
		"happy", "great", "love", "excellent", "amazing", "wonderful",
		"fantastic", "good", "awesome", "perfect", "joy", "beautiful",
		"best", "brilliant", "delighted", "excited", "pleased",
		"heureux", "super", "magnifique", "formidable", "parfait",
		"adore", "aime", "content", "g\u00e9nial", "merveilleux", "bravo",
	}
	negativeWords := []string{
		"sad", "hate", "terrible", "awful", "horrible", "bad",
		"worst", "angry", "disappointed", "upset", "annoyed", "frustrated",
		"depressed", "miserable", "poor", "useless", "failure",
		"triste", "d\u00e9teste", "affreux", "nul", "horrible", "mauvais",
		"d\u00e9\u00e7u", "\u00e9nerv\u00e9", "furieux", "mis\u00e9rable", "ennuyeux",
	}

	var pos, neg int
	for _, w := range positiveWords {
		if strings.Contains(lower, w) {
			pos++
		}
	}
	for _, w := range negativeWords {
		if strings.Contains(lower, w) {
			neg++
		}
	}

	switch {
	case pos > 0 && neg > 0:
		return heuristicResult("mixed", langCode), false, nil
	case pos > 0:
		return heuristicResult("positive", langCode), false, nil
	case neg > 0:
		return heuristicResult("negative", langCode), false, nil
	default:
		return heuristicResult("neutral", langCode), false, nil
	}
}
