package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/go-github/v66/github"
	"github.com/mhcolburn/policybot/internal/config"
	"github.com/mhcolburn/policybot/internal/rules"
	"github.com/sethvargo/go-githubactions"
	"golang.org/x/oauth2"
)

func main() {
	action := githubactions.New()
	if err := run(action); err != nil {
		action.Fatalf("%s", err)
	}
}

func run(action *githubactions.Action) error {
	cfg := config.LoadConfig(action)

	ghCtx, err := action.Context()
	if err != nil {
		return fmt.Errorf("failed to read GitHub context: %w", err)
	}

	pr, ok := ghCtx.Event["pull_request"].(map[string]any)
	if !ok || pr == nil {
		return fmt.Errorf("PolicyBot only runs on pull request events")
	}

	owner, repoName := ghCtx.Repo()
	prNumber := intFromAny(pr["number"])
	prTitle, _ := pr["title"].(string)
	prBody, _ := pr["body"].(string)
	if pr["body"] == nil {
		prBody = ""
	}

	var allErrors []rules.Violation

	if cfg.CheckPrTitle {
		action.Infof("🔍 Checking PR title...")
		allErrors = append(allErrors, rules.CheckPRTitle(prTitle, cfg.AllowedTypes)...)
	}

	if cfg.MinDescriptionLength > 0 {
		action.Infof("🔍 Checking PR description...")
		allErrors = append(allErrors, rules.CheckPRDescription(prBody, cfg.MinDescriptionLength)...)
	}

	if cfg.CheckCommits {
		action.Infof("🔍 Checking commit messages...")
		token := action.GetInput("github-token")
		commits, listErr := listPRCommits(context.Background(), token, owner, repoName, prNumber)
		if listErr != nil {
			action.Warningf("Could not list commits: %s", listErr)
		} else {
			allErrors = append(allErrors, rules.CheckCommits(commits, cfg.AllowedTypes)...)
		}
	}

	if len(allErrors) == 0 {
		action.Infof("✅ All checks passed!")
		return nil
	}

	summary := buildSummary(allErrors)
	if writeErr := writeStepSummary(summary); writeErr != nil {
		action.Warningf("Could not write job summary: %s", writeErr)
	}

	var lines []string
	for _, e := range allErrors {
		lines = append(lines, "- "+e.Rule)
	}
	return fmt.Errorf("%d policy violation(s) found:\n%s", len(allErrors), strings.Join(lines, "\n"))
}

func listPRCommits(ctx context.Context, token, owner, repo string, prNumber int) ([]rules.Commit, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	opts := &github.ListOptions{PerPage: 100}
	var out []rules.Commit
	for {
		commits, resp, err := client.PullRequests.ListCommits(ctx, owner, repo, prNumber, opts)
		if err != nil {
			return nil, err
		}
		for _, c := range commits {
			msg := ""
			sha := ""
			if c.SHA != nil {
				sha = *c.SHA
			}
			if c.Commit != nil && c.Commit.Message != nil {
				msg = *c.Commit.Message
			}
			out = append(out, rules.Commit{SHA: sha, Message: msg})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return out, nil
}

func buildSummary(errors []rules.Violation) string {
	var b strings.Builder
	b.WriteString("## PolicyBot Report\n\n")
	b.WriteString(fmt.Sprintf("Found **%d** issue(s) to address:\n\n", len(errors)))
	for _, err := range errors {
		b.WriteString(fmt.Sprintf("### ❌ %s\n\n", err.Rule))
		if err.Message != "" {
			b.WriteString(fmt.Sprintf("**Message:** `%s`\n\n", err.Message))
		}
		if err.Current != "" {
			b.WriteString(fmt.Sprintf("**Current:** %s\n\n", err.Current))
		}
		if err.Fix != "" {
			b.WriteString(fmt.Sprintf("💡 %s\n\n", err.Fix))
		}
		b.WriteString("---\n\n")
	}
	return b.String()
}

func writeStepSummary(content string) error {
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
