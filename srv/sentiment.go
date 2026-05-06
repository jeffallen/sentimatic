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

const sentimentSystemPrompt = `You are a sentiment analyzer. Analyze the sentiment of the user's text and respond with ONLY a JSON object in this exact format:
{"sentiment": "positive|negative|neutral|mixed|profane", "explanation": "brief reason"}

Use "profane" if the text contains profanity, vulgar language, or offensive content. Otherwise classify as positive, negative, neutral, or mixed.`

// AnalyzeSentiment classifies the sentiment of text via an OpenAI-compatible API.
// When no API key is provided it falls back to a keyword-based heuristic.
func AnalyzeSentiment(ctx context.Context, text, apiURL, apiKey, model string) (sentiment string, isProfane bool, err error) {
	if apiKey == "" {
		return analyzeWithHeuristic(text)
	}

	reqBody := ChatCompletionRequest{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: sentimentSystemPrompt},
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
		return analyzeWithHeuristic(text)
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

// analyzeWithHeuristic performs simple keyword-based sentiment analysis.
func analyzeWithHeuristic(text string) (string, bool, error) {
	lower := strings.ToLower(text)

	profaneWords := []string{
		"fuck", "shit", "damn", "ass", "bitch", "bastard", "crap",
		"piss", "dick", "cock", "pussy", "slut", "whore", "fag",
	}
	for _, w := range profaneWords {
		if strings.Contains(lower, w) {
			return "profane", true, nil
		}
	}

	positiveWords := []string{
		"happy", "great", "love", "excellent", "amazing", "wonderful",
		"fantastic", "good", "awesome", "perfect", "joy", "beautiful",
		"best", "brilliant", "delighted", "excited", "pleased",
	}
	negativeWords := []string{
		"sad", "hate", "terrible", "awful", "horrible", "bad",
		"worst", "angry", "disappointed", "upset", "annoyed", "frustrated",
		"depressed", "miserable", "poor", "useless", "failure",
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
		return "mixed", false, nil
	case pos > 0:
		return "positive", false, nil
	case neg > 0:
		return "negative", false, nil
	default:
		return "neutral", false, nil
	}
}
