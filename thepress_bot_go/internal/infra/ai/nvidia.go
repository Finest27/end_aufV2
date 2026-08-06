package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	
	"thepress_bot_go/internal/domain/services"
	"thepress_bot_go/internal/infra/utils"
	"time"
)

type NvidiaProvider struct {
	APIKey       string
	SystemPrompt string
	TextModels   []string
	ImageModel   string
	Client       *http.Client
}

func NewNvidiaProvider(apiKey, sysPrompt string) *NvidiaProvider {
	return &NvidiaProvider{
		APIKey:       apiKey,
		SystemPrompt: sysPrompt,
		TextModels: []string{
			"meta/llama-3.1-70b-instruct",
			"meta/llama-3.1-8b-instruct",
			"nvidia/nemotron-4-340b-instruct",
		},
		ImageModel: "stabilityai/sdxl-turbo",
		Client:     &http.Client{Timeout: 300 * time.Second},
	}
}

func (n *NvidiaProvider) ProcessImage(ctx context.Context, imageBytes []byte, prompt string) ([]byte, error) {
	encoded := base64.StdEncoding.EncodeToString(imageBytes)
	url := fmt.Sprintf("https://ai.api.nvidia.com/v1/genai/%s", n.ImageModel)
	bodyData := map[string]interface{}{
		"text_prompts":   []map[string]interface{}{{"text": prompt, "weight": 1.0}},
		"init_image":     encoded,
		"image_strength": 0.35,
		"cfg_scale":      7,
		"sampler":        "K_EULER_ANCESTRAL",
		"steps":          2,
	}
	reqBody, err := json.Marshal(bodyData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+n.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.Client.Do(req)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	
	var result struct {
		Artifacts []struct {
			Base64 string `json:"base64"`
		} `json:"artifacts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if len(result.Artifacts) == 0 { return nil, fmt.Errorf("no image returned") }
	return base64.StdEncoding.DecodeString(result.Artifacts[0].Base64)
}

func (n *NvidiaProvider) ProcessArticle(ctx context.Context, title, content string) (*services.AIResult, error) {
	url := "https://integrate.api.nvidia.com/v1/chat/completions"

	utils.BroadcastLog("[AI] Starting Multi-Stage Rewriting Pipeline for: %s", title)

	// Multi-Stage Rewriting Pipeline
	// Stage 1: Extraction & Summarization
	stage1Prompt := fmt.Sprintf(`You are a research editor preparing background material for a journalist.

TASK: Analyze the article below and produce an ENRICHED RESEARCH BRIEF that includes:

1. CORE FACTS (from the article):
   - Key named entities (people, organizations, places, dates)
   - Verified statistics and data points
   - Direct quotes (if any)
   - Sequence of events in chronological order

2. ESSENTIAL CONTEXT (add from your knowledge if widely known):
   - Historical background relevant to this story
   - Why this matters — the stakes and broader implications
   - Who is affected and how
   - Any relevant trends, patterns, or precedents

3. STORY ANGLES:
   - The single most newsworthy element
   - Follow-up questions a reader would naturally ask
   - A plausible "what happens next" scenario

OUTPUT: Write this as flowing prose sections. Be thorough — the journalist needs
enough material to write a complete 750-900 word article entirely from your brief.

Article Title: %s

Article Content:
%s`, title, content)

	var facts string
	var stage1Err error
	for _, m := range n.TextModels {
		facts, stage1Err = n.runSimpleCompletion(ctx, url, m, stage1Prompt)
		if stage1Err == nil && len(facts) > 100 {
			utils.BroadcastLog("[AI] Stage 1 enrichment complete using %s (%d chars)", m, len(facts))
			break
		}
		utils.BroadcastLog("[AI WARNING] Stage 1 failed with %s: %v. Trying next model.", m, stage1Err)
	}
	if stage1Err != nil || len(facts) < 100 {
		utils.BroadcastLog("[AI WARNING] All Stage 1 models failed. Using raw content for Stage 2.")
		facts = fmt.Sprintf("Title: %s\n\n%s", title, content)
	}

	// Stage 2: Localization & Stylistic Adaptation (Armenian) and JSON output
	userPrompt := fmt.Sprintf("Based on these facts, write a high-quality journalistic article in Armenian.\nFacts:\n%s", facts)
	
	var res *services.AIResult
	var lastErr error
	
	// Circuit Breaker / Fallback Logic
	for _, model := range n.TextModels {
		res, lastErr = n.tryModel(ctx, url, model, userPrompt)
		if lastErr == nil && res != nil { 
			utils.BroadcastLog("[AI SUCCESS] Article rewritten successfully using %s", model)
			return res, nil 
		}
		
		// SCHEME 2: AI Self-Correction if JSON is invalid
		if lastErr != nil && (res == nil) {
			utils.BroadcastLog("[AI] JSON error with %s, attempting self-correction...", model)
			retryPrompt := userPrompt + "\n\nCRITICAL: Your previous response was not a valid JSON. Output ONLY the JSON object, no markdown, no conversational text. Include fields: rewritten, description, keywords, slug, category, tags, image_alt."
			res, lastErr = n.tryModel(ctx, url, model, retryPrompt)
			if lastErr == nil && res != nil { 
				utils.BroadcastLog("[AI SUCCESS] Article rewritten successfully after correction using %s", model)
				return res, nil 
			}
		}
		
		utils.BroadcastLog("[AI] Model %s failed: %v", model, lastErr)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("circuit breaker triggered: all models failed. Last error: %w", lastErr)
}

func (n *NvidiaProvider) runSimpleCompletion(ctx context.Context, url, model, prompt string) (string, error) {
	bodyData := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a research editor and expert journalist. Provide thorough, well-structured analysis."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.1,
		"max_tokens":  2048,
	}
	return n.executeRequest(ctx, url, bodyData)
}

func (n *NvidiaProvider) tryModel(ctx context.Context, url, model, prompt string) (*services.AIResult, error) {
	bodyData := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": n.SystemPrompt},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.6,
		"response_format": map[string]string{"type": "json_object"},
	}
	
	raw, err := n.executeRequest(ctx, url, bodyData)
	if err != nil { return nil, err }
	
	var aiRes services.AIResult
	clean := utils.CleanJSON(raw)
	if err := json.Unmarshal([]byte(clean), &aiRes); err != nil {
		return nil, err
	}
	return &aiRes, nil
}

func (n *NvidiaProvider) executeRequest(ctx context.Context, url string, bodyData interface{}) (string, error) {
	bodyBytes, err := json.Marshal(bodyData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+n.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.Client.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API error %d", resp.StatusCode)
	}
	
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}
	if len(result.Choices) == 0 { return "", fmt.Errorf("no response") }
	return result.Choices[0].Message.Content, nil
}

func (n *NvidiaProvider) Close() {}
