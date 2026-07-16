package rules

import "testing"

func TestCheckCommits(t *testing.T) {
	allowedTypes := []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"}

	t.Run("passes for valid conventional commit", func(t *testing.T) {
		commits := []Commit{
			{SHA: "abc123", Message: "feat: add login flow"},
			{SHA: "abc124", Message: "fix(api): handle null response"},
			{SHA: "abc125", Message: "docs(readme): update installation guide"},
			{SHA: "abc126", Message: "feat!: breaking change"},
			{SHA: "abc127", Message: "fix(core)!: major refactor"},
		}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d: %+v", len(errors), errors)
		}
	})

	t.Run("fails for missing type prefix", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: "add login flow"}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "conventional-commit" {
			t.Errorf("expected type conventional-commit, got %s", errors[0].Type)
		}
	})

	t.Run("fails for invalid type", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: "wtf: this is wrong"}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
		if errors[0].Type != "invalid-type" {
			t.Errorf("expected type invalid-type, got %s", errors[0].Type)
		}
	})

	t.Run("skips merge commits", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: "Merge branch main into feature"}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("skips revert commits", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: `Revert "feat: add login flow"`}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("handles scope with breaking change", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: "feat(auth)!: rewrite auth module"}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("handles multiline commit messages", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: "feat: add login flow\n\nThis is the body\nwith multiple lines"}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 0 {
			t.Fatalf("expected 0 errors, got %d", len(errors))
		}
	})

	t.Run("handles empty commit message", func(t *testing.T) {
		commits := []Commit{{SHA: "abc123", Message: ""}}
		errors := CheckCommits(commits, allowedTypes)
		if len(errors) != 1 {
			t.Fatalf("expected 1 error, got %d", len(errors))
		}
	})
}
