package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"ai-clinic-system/internal/models"
	"github.com/sashabaranov/go-openai"
)

type LLMClient struct {
	client *openai.Client
}

func NewLLMClient(apiKey string) *LLMClient {
	return &LLMClient{
		client: openai.NewClient(apiKey),
	}
}

func (l *LLMClient) ParseClinicNote(ctx context.Context, input string) (*models.LLMParsedData, error) {
	prompt := `You are an AI assistant for a clinic. Parse the following doctor's note into a structured JSON object.
	The JSON MUST exactly match the following format, with no markdown formatting or extra text. Output valid JSON only.
	{
		"drugs": [
			{"name": "DrugName", "dosage": "500mg", "frequency": "twice a day", "duration": "5 days", "quantity": 10}
		],
		"lab_tests": [
			{"test_name": "TestName", "reason": "suspect infection"}
		],
		"observations": [
			{"note": "Patient complains of headache and fever."}
		]
	}

	Doctor's Note:
	"` + input + `"`

	resp, err := l.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:       openai.GPT3Dot5Turbo,
			Temperature: 0.1,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: "You extract structured medical data from clinic notes.",
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("error calling openai: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned by openai")
	}

	jsonResponse := resp.Choices[0].Message.Content

	// clean up json if markdown was returned
	jsonResponse = strings.TrimPrefix(jsonResponse, "```json")
	jsonResponse = strings.TrimSuffix(jsonResponse, "```")
	jsonResponse = strings.TrimSpace(jsonResponse)

	var parsedData models.LLMParsedData
	err = json.Unmarshal([]byte(jsonResponse), &parsedData)
	if err != nil {
		return nil, fmt.Errorf("error decoding json from llm: %w\nLLM Response was: %s", err, jsonResponse)
	}

	return &parsedData, nil
}
