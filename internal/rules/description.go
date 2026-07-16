package rules

import (
	"fmt"
	"strings"
)

// CheckPRDescription validates that a PR body meets the minimum length.
func CheckPRDescription(prBody string, minLength int) []Violation {
	var errors []Violation

	if minLength <= 0 {
		return errors
	}

	body := strings.TrimSpace(prBody)
	if len(body) < minLength {
		errors = append(errors, Violation{
			Type:    "pr-description-too-short",
			Rule:    fmt.Sprintf("PR description must be at least %d characters", minLength),
			Current: fmt.Sprintf("%d characters", len(body)),
			Fix:     fmt.Sprintf("Add %d more characters describing what this PR does and why", minLength-len(body)),
		})
	}

	return errors
}
