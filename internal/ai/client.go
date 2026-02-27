package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
)

type Client interface {
	Complete(systemPrompt, userPrompt string) (string, error)
}

type OpenAIClient struct {
	APIKey string
	Model  string
}

func (c *OpenAIClient) Complete(systemPrompt, userPrompt string) (string, error) {
	if c.APIKey == "" {
		return "", errors.New("missing OpenAI API key")
	}

	reqBody := map[string]interface{}{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0,
	}

	data, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(
		"POST",
		"https://api.openai.com/v1/chat/completions",
		bytes.NewReader(data),
	)
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", errors.New("empty AI response")
	}

	return result.Choices[0].Message.Content, nil
}