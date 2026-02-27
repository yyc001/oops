package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxRecent = 20 // 只保留最近 20 条命令

type Event struct {
	Timestamp time.Time `json:"timestamp"`
	Shell     string    `json:"shell,omitempty"`
	Command   string    `json:"command"`
	CWD       string    `json:"cwd,omitempty"`
	ExitCode  int       `json:"exit_code"`
	Output    string    `json:"output,omitempty"`
}

var (
	recent []Event
	mu     sync.Mutex
)

func historyPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "oops", "history.ndjson"), nil
}

// Append adds a new event to memory and persists asynchronously
func Append(event Event) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	event.Command = strings.TrimSpace(event.Command)
	event.Output = strings.TrimSpace(event.Output)
	if event.Command == "" {
		return nil
	}
	if len(event.Output) > 2000 {
		event.Output = event.Output[:2000]
	}

	mu.Lock()
	defer mu.Unlock()

	// 内存环形缓冲
	if len(recent) >= maxRecent {
		recent = recent[1:]
	}
	recent = append(recent, event)

	// 异步持久化
	go func(ev Event) {
		path, err := historyPath()
		if err != nil {
			return
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		defer f.Close()

		b, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, _ = f.Write(append(b, '\n'))
	}(event)

	return nil
}

// Recent returns the most recent n events from memory
func Recent(limit int) []Event {
	if limit <= 0 {
		return []Event{}
	}
	mu.Lock()
	defer mu.Unlock()

	if limit > len(recent) {
		limit = len(recent)
	}
	return append([]Event(nil), recent[len(recent)-limit:]...)
}

// PromptContext formats events for AI prompt
func PromptContext(events []Event) string {
	if len(events) == 0 {
		return "(no shell history available)"
	}
	var b strings.Builder
	for _, e := range events {
		b.WriteString(strings.TrimSpace(e.Command))
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}
