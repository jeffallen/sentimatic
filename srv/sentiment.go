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

// AnalysisResult holds the sentiment result plus raw API debug info.
type AnalysisResult struct {
	Sentiment   string
	IsProfane   bool
	APIRequest  string // pretty-printed JSON (key redacted)
	APIResponse string // raw JSON response body
}

func prettyJSON(data []byte) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return string(data)
	}
	return buf.String()
}

// AnalyzeSentiment classifies the sentiment of text via an OpenAI-compatible API.
func AnalyzeSentiment(ctx context.Context, text, apiURL, apiKey, model, langCode string) (AnalysisResult, error) {
	reqBody := ChatCompletionRequest{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: sentimentSystemPrompt(langCode)},
			{Role: "user", Content: text},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return AnalysisResult{}, fmt.Errorf("marshal request: %w", err)
	}

	// Build the debug request: include endpoint + headers + body, but redact the key.
	endpoint := strings.TrimRight(apiURL, "/") + "/chat/completions"
	debugReq := fmt.Sprintf("POST %s\nAuthorization: Bearer ****\nContent-Type: application/json\n\n%s", endpoint, prettyJSON(jsonData))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return AnalysisResult{}, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return AnalysisResult{APIRequest: debugReq, APIResponse: fmt.Sprintf("(network error: %v)", err)},
			fmt.Errorf("API request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	debugResp := fmt.Sprintf("HTTP %d\n\n%s", resp.StatusCode, prettyJSON(respBody))

	if resp.StatusCode != http.StatusOK {
		return AnalysisResult{APIRequest: debugReq, APIResponse: debugResp},
			fmt.Errorf("API status %d: %s", resp.StatusCode, string(respBody))
	}

	var completionResp ChatCompletionResponse
	if err := json.Unmarshal(respBody, &completionResp); err != nil {
		return AnalysisResult{APIRequest: debugReq, APIResponse: debugResp},
			fmt.Errorf("decode response: %w", err)
	}
	if len(completionResp.Choices) == 0 {
		return AnalysisResult{APIRequest: debugReq, APIResponse: debugResp},
			fmt.Errorf("no choices in response")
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
		var sentiment string
		var isProfane bool
		switch {
		case strings.Contains(lower, "profane"):
			sentiment, isProfane = "profane", true
		case strings.Contains(lower, "positive"):
			sentiment = "positive"
		case strings.Contains(lower, "negative"):
			sentiment = "negative"
		case strings.Contains(lower, "mixed"):
			sentiment = "mixed"
		default:
			sentiment = "neutral"
		}
		return AnalysisResult{Sentiment: sentiment, IsProfane: isProfane, APIRequest: debugReq, APIResponse: debugResp}, nil
	}

	sentiment := strings.ToLower(result.Sentiment)
	isProfane := sentiment == "profane"
	if result.Explanation != "" {
		sentiment = sentiment + ": " + result.Explanation
	}
	return AnalysisResult{Sentiment: sentiment, IsProfane: isProfane, APIRequest: debugReq, APIResponse: debugResp}, nil
}

