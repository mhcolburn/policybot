package rules

import "testing"

func TestCheckPRDescription(t *testing.T) {
	t.Run("passes when min length is 0 (disabled)", func(t *testing.T) {
		errors := CheckPRDescription("", 0)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("passes when description meets minimum length", func(t *testing.T) {
		errors := CheckPRDescription("This is a sufficiently long PR description that explains what the change does and why.", 30)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("fails when description is too short", func(t *testing.T) {
		errors := CheckPRDescription("Short", 30)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "pr-description-too-short" {
			t.Errorf("expected type pr-description-too-short, got %s", errors[0].Type)
		}
	})

	t.Run("handles empty body", func(t *testing.T) {
		errors := CheckPRDescription("", 30)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
	})
}
