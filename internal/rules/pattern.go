package rules

import "regexp"

// ConventionalPattern matches Conventional Commits: type(optional-scope)!: description
var ConventionalPattern = regexp.MustCompile(
	`^(?P<type>[a-z]+)(\((?P<scope>[^)]*)\))?(?P<breaking>!)?:\s*(?P<description>.+)$`,
)

// MergeOrRevert matches merge and revert commit first lines to skip.
var MergeOrRevert = regexp.MustCompile(`^(Merge|Revert)`)

// Violation is a policy check failure.
type Violation struct {
	Type    string `json:"type"`
	Rule    string `json:"rule"`
	Fix     string `json:"fix,omitempty"`
	Message string `json:"message,omitempty"`
	SHA     string `json:"sha,omitempty"`
	Current string `json:"current,omitempty"`
}

// ExtractType returns the Conventional Commits type from a match, or empty if no type group.
func ExtractType(match []string) string {
	names := ConventionalPattern.SubexpNames()
	for i, name := range names {
		if name == "type" && i < len(match) {
			return match[i]
		}
	}
	return ""
}
