package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sethvargo/go-githubactions"
)

// Config holds PolicyBot runtime configuration.
type Config struct {
	CheckCommits         bool
	CheckPrTitle         bool
	MinDescriptionLength int
	AllowedTypes         []string
}

const defaultAllowedTypes = "feat,fix,docs,style,refactor,perf,test,build,ci,chore,revert"

// LoadConfig loads configuration from action inputs and an optional repo config file.
// Inputs take precedence over config file values.
func LoadConfig(action *githubactions.Action) Config {
	configPath := action.GetInput("config-path")
	fileConfig := map[string]string{}

	if configPath != "" {
		workspace := os.Getenv("GITHUB_WORKSPACE")
		if workspace == "" {
			workspace = "."
		}
		fullPath := filepath.Join(workspace, configPath)
		if data, err := os.ReadFile(fullPath); err == nil {
			fileConfig = ParseSimpleConfig(string(data))
		}
	}

	checkCommits := firstNonEmpty(action.GetInput("check-commits"), fileConfig["check_commits"], "true")
	checkPrTitle := firstNonEmpty(action.GetInput("check-pr-title"), fileConfig["check_pr_title"], "true")
	minDesc := firstNonEmpty(action.GetInput("min-description-length"), fileConfig["min_description_length"], "0")
	allowed := firstNonEmpty(action.GetInput("allowed-types"), fileConfig["allowed_types"], defaultAllowedTypes)

	minLength, err := strconv.Atoi(minDesc)
	if err != nil {
		minLength = 0
	}

	return Config{
		CheckCommits:         strings.EqualFold(checkCommits, "true"),
		CheckPrTitle:         strings.EqualFold(checkPrTitle, "true"),
		MinDescriptionLength: minLength,
		AllowedTypes:         splitTypes(allowed),
	}
}

// ParseSimpleConfig parses a simple key: value config file (not full YAML).
func ParseSimpleConfig(content string) map[string]string {
	config := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "---") {
			continue
		}
		colonIdx := strings.Index(trimmed, ":")
		if colonIdx == -1 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colonIdx])
		value := strings.TrimSpace(trimmed[colonIdx+1:])
		if len(value) >= 2 {
			if (value[0] == '\'' && value[len(value)-1] == '\'') ||
				(value[0] == '"' && value[len(value)-1] == '"') {
				value = value[1 : len(value)-1]
			}
		}
		config[key] = value
	}
	return config
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func splitTypes(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
