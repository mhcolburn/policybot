package rules

import (
	"fmt"
	"strings"
)

// CheckPRTitle validates that a PR title follows Conventional Commits format.
func CheckPRTitle(prTitle string, allowedTypes []string) []Violation {
	var errors []Violation

	if strings.TrimSpace(prTitle) == "" {
		errors = append(errors, Violation{
			Type: "empty-pr-title",
			Rule: "PR title must not be empty",
			Fix:  "Add a PR title following Conventional Commits format (e.g., `feat: add login flow`)",
		})
		return errors
	}

	match := ConventionalPattern.FindStringSubmatch(prTitle)
	if match == nil {
		suggestion := "feat: " + truncate(prTitle, 50)
		errors = append(errors, Violation{
			Type: "pr-title-format",
			Rule: "PR title must follow Conventional Commits format: type(optional-scope): description",
			Fix:  fmt.Sprintf("Try: `%s`", suggestion),
		})
		return errors
	}

	titleType := ExtractType(match)
	allowed := toSet(allowedTypes)
	if !allowed[titleType] {
		errors = append(errors, Violation{
			Type: "invalid-pr-title-type",
			Rule: fmt.Sprintf("PR title type must be one of: %s", strings.Join(allowedTypes, ", ")),
			Fix:  fmt.Sprintf("Replace \"%s\" with one of: %s", titleType, strings.Join(allowedTypes, ", ")),
		})
	}

	return errors
}
