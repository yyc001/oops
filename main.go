package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"oops/internal/ai"
	"oops/internal/config"
	"oops/internal/history"
	"oops/internal/setup"
)

func main() {
	if tryHandleHookCommand(os.Args[1:]) {
		return
	}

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
		events := history.Recent(12)
		historyContext := history.PromptContext(events)
		chatUserPrompt := ai.BuildNormalChatUserPrompt(userPrompt, historyContext)

		chatOutput, err := client.Complete(
			ai.NormalChatSystemPrompt,
			chatUserPrompt,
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

func tryHandleHookCommand(args []string) bool {
	if len(args) < 2 {
		return false
	}
	if args[0] != "hook" || args[1] != "log" {
		return false
	}

	if err := runHookLog(args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "hook log error:", err)
		os.Exit(1)
	}
	return true
}

func runHookLog(args []string) error {
	fs := flag.NewFlagSet("hook log", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var shell string
	var cmd string
	var cwd string
	var output string
	var exitCode int

	fs.StringVar(&shell, "shell", "", "shell name")
	fs.StringVar(&cmd, "cmd", "", "executed command")
	fs.StringVar(&cwd, "cwd", "", "working directory")
	fs.StringVar(&output, "out", "", "command output, or '-' to read stdin")
	fs.IntVar(&exitCode, "exit", 0, "command exit code")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return fmt.Errorf("missing -cmd")
	}

	if output == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		output = string(data)
	}

	// return nil
	return history.Append(history.Event{
		Shell:    strings.TrimSpace(shell),
		Command:  cmd,
		CWD:      strings.TrimSpace(cwd),
		ExitCode: exitCode,
		Output:   output,
	})
}
