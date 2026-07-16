package rules

import (
	"fmt"
	"strings"
)

// Commit is a minimal commit representation for Conventional Commits checks.
type Commit struct {
	SHA     string
	Message string
}

// CheckCommits validates that commit messages follow Conventional Commits format.
func CheckCommits(commits []Commit, allowedTypes []string) []Violation {
	var errors []Violation
	allowed := toSet(allowedTypes)

	for _, commit := range commits {
		message := firstLine(commit.Message)

		if MergeOrRevert.MatchString(message) {
			continue
		}

		match := ConventionalPattern.FindStringSubmatch(message)
		if match == nil {
			suggestion := "feat: " + truncate(message, 50)
			errors = append(errors, Violation{
				Type:    "conventional-commit",
				SHA:     commit.SHA,
				Message: message,
				Rule:    "Must follow Conventional Commits format: type(optional-scope): description",
				Fix:     fmt.Sprintf("Try: `%s`", suggestion),
			})
			continue
		}

		commitType := ExtractType(match)
		if !allowed[commitType] {
			errors = append(errors, Violation{
				Type:    "invalid-type",
				SHA:     commit.SHA,
				Message: message,
				Rule:    fmt.Sprintf("Commit type must be one of: %s", strings.Join(allowedTypes, ", ")),
				Fix:     fmt.Sprintf("Replace \"%s\" with one of: %s", commitType, strings.Join(allowedTypes, ", ")),
			})
		}
	}

	return errors
}

func firstLine(message string) string {
	line, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(line)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}
