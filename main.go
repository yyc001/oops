package main

import (
	"fmt"
	"os"

	"oops/internal/ai"
	"oops/internal/config"
	"oops/internal/setup"
)

func main() {
	cfg, err := config.Load()
	if err != nil || !cfg.HasValidKey() {
		_ = setup.RunWizard()
		return
	}

	if len(os.Args) < 2 {
		fmt.Println("Oops is ready. Try: oops \"change the API key\"")
		return
	}

	userPrompt := os.Args[1]

	client := &ai.OpenAIClient{
		APIKey: cfg.OpenAI.APIKey,
		Model:  cfg.OpenAI.Model,
	}

	aiOutput, err := client.Complete(
		ai.ConfigDecisionSystemPrompt,
		userPrompt,
	)
	if err != nil {
		fmt.Println("AI error:", err)
		return
	}

	switch ai.ParseDecision(aiOutput) {
	case ai.DecisionRunSetup:
		_ = setup.RunWizard()
	case ai.DecisionNormalChat:
		chatOutput, err := client.Complete(
			ai.NormalChatSystemPrompt,
			userPrompt,
		)
		if err != nil {
			fmt.Println("AI error:", err)
			return
		}
		fmt.Println(chatOutput)
	default:
		fmt.Println("Unsupported decision.")
	}
}