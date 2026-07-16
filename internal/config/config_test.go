package config

import "testing"

func TestParseSimpleConfig(t *testing.T) {
	t.Run("parses simple key-value config", func(t *testing.T) {
		yaml := `
            check_commits: true
            check_pr_title: false
            min_description_length: 50
            allowed_types: feat,fix,docs
        `
		cfg := ParseSimpleConfig(yaml)
		if cfg["check_commits"] != "true" {
			t.Errorf("check_commits = %q", cfg["check_commits"])
		}
		if cfg["check_pr_title"] != "false" {
			t.Errorf("check_pr_title = %q", cfg["check_pr_title"])
		}
		if cfg["min_description_length"] != "50" {
			t.Errorf("min_description_length = %q", cfg["min_description_length"])
		}
		if cfg["allowed_types"] != "feat,fix,docs" {
			t.Errorf("allowed_types = %q", cfg["allowed_types"])
		}
	})

	t.Run("ignores comments", func(t *testing.T) {
		yaml := "# This is a comment\ncheck_commits: true"
		cfg := ParseSimpleConfig(yaml)
		if cfg["check_commits"] != "true" {
			t.Errorf("check_commits = %q", cfg["check_commits"])
		}
		if len(cfg) != 1 {
			t.Errorf("expected 1 key, got %d", len(cfg))
		}
	})

	t.Run("handles quoted values", func(t *testing.T) {
		yaml := `allowed_types: "feat,fix"`
		cfg := ParseSimpleConfig(yaml)
		if cfg["allowed_types"] != "feat,fix" {
			t.Errorf("allowed_types = %q", cfg["allowed_types"])
		}
	})

	t.Run("returns empty object for empty input", func(t *testing.T) {
		cfg := ParseSimpleConfig("")
		if len(cfg) != 0 {
			t.Errorf("expected empty map, got %+v", cfg)
		}
	})
}
