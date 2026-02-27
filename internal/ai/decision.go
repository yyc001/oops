package ai

import "strings"

type Decision int

const (
	DecisionNormalChat Decision = iota
	DecisionRunSetup
)

func ParseDecision(output string) Decision {
	output = strings.TrimSpace(output)

	if strings.HasPrefix(output, "ACTION: RUN_SETUP") {
		return DecisionRunSetup
	}
	return DecisionNormalChat
}