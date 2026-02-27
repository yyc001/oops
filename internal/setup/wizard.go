package setup

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"oops/internal/config"

	"golang.org/x/term"
)

// RunWizard guides the user through first-time setup
func RunWizard() error {
	fmt.Println("🐙 Welcome to Oops CLI!")

	existingCfg, err := config.Load()
	if err == nil && existingCfg.HasValidKey() {
		fmt.Println("Let's update your Oops configuration.")
	} else {
		fmt.Println("Let's set up your Oops configuration.")
	}

	backend := chooseBackend()
	cfg := &config.Config{
		Backend: backend,
	}

	switch backend {
	case "openai":
		key := promptSecret("Enter your OpenAI API key")
		cfg.OpenAI.APIKey = key
		cfg.OpenAI.Model = "gpt-4o-mini"
	default:
		fmt.Println("⚠️ This backend is not implemented yet. Exiting.")
		os.Exit(1)
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("\n✅ Configuration saved successfully!")
	fmt.Println("🎉 You're all set!")
	fmt.Println(`Try: oops "how to find files larger than 1GB"`)
	return nil
}

// chooseBackend prompts the user to select a backend
func chooseBackend() string {
	fmt.Println("Please choose an AI backend:")
	fmt.Println("  1) OpenAI")
	fmt.Println("  2) Anthropic (coming soon)")
	fmt.Println("  3) Google Gemini (coming soon)")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Enter choice [1-3]: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Println("✅ You chose OpenAI")
			return "openai"
		case "2", "3":
			fmt.Println("⏳ This backend is not available yet. Please choose 1.")
		default:
			fmt.Println("❌ Invalid choice, try again.")
		}
	}
}

// promptSecret reads sensitive input without echoing
func promptSecret(label string) string {
	fmt.Printf("%s (input will be hidden):\n> ", label)

	byteKey, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Println("❌ Failed to read input")
		os.Exit(1)
	}

	input := strings.TrimSpace(string(byteKey))
	if input == "" {
		fmt.Println("⚠️ No input provided, please try again.")
		return promptSecret(label)
	}
	return input
}
