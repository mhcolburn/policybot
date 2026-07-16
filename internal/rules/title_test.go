package rules

import "testing"

func TestCheckPRTitle(t *testing.T) {
	allowedTypes := []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"}

	t.Run("passes for valid PR title", func(t *testing.T) {
		errors := CheckPRTitle("feat: add login flow", allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("passes for valid PR title with scope", func(t *testing.T) {
		errors := CheckPRTitle("fix(api): handle timeout errors", allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("fails for missing type prefix", func(t *testing.T) {
		errors := CheckPRTitle("add login flow", allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "pr-title-format" {
			t.Errorf("expected type pr-title-format, got %s", errors[0].Type)
		}
	})

	t.Run("fails for invalid type", func(t *testing.T) {
		errors := CheckPRTitle("wtf: this is wrong", allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "invalid-pr-title-type" {
			t.Errorf("expected type invalid-pr-title-type, got %s", errors[0].Type)
		}
	})

	t.Run("fails for empty PR title", func(t *testing.T) {
		errors := CheckPRTitle("", allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "empty-pr-title" {
			t.Errorf("expected type empty-pr-title, got %s", errors[0].Type)
		}
	})

	t.Run("passes for breaking change PR title", func(t *testing.T) {
		errors := CheckPRTitle("feat!: rewrite entire module", allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})
}
