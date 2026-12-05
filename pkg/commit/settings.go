package commit

import (
	"fmt"
	"strings"
	"time"

	"github.com/hasansino/commit/pkg/commit/modules"
	"github.com/hasansino/commit/pkg/commit/providers/local"
)

type Settings struct {
	Providers          []string      // AI providers to use, each as "provider" or "provider:model"
	Timeout            time.Duration // Timeout for API requests
	CustomPrompt       string        // Custom prompt template for commit messages
	Auto               bool          // Automatically select a suggestion without interactive mode
	DryRun             bool          // Show what would be committed without actually committing
	ExcludePatterns    []string      // File patterns to exclude from the commit
	IncludePatterns    []string      // File patterns to include in the commit
	MultiLine          bool          // Use multi-line commit messages
	Push               bool          // Push after commit
	Tag                string        // Tag increment type: major, minor, or patch
	UseGlobalGitignore bool          // Use global gitignore from git config core.excludesFile
	MaxDiffSizeBytes   int           // Maximum diff size in bytes to consider for commit message generation
	JiraTaskPosition   string        // Jira task position: prefix/infix/suffix/none
	JiraTaskStyle      string        // Jira task style: plain/plain-colon/brackets/parens
}

func (o *Settings) Validate() error {
	if o == nil {
		return fmt.Errorf("options cannot be nil")
	}
	if o.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than zero")
	}
	if o.Tag != "" && o.Tag != "major" && o.Tag != "minor" && o.Tag != "patch" {
		return fmt.Errorf("invalid tag increment type: %s (must be major, minor, or patch)", o.Tag)
	}
	if o.MaxDiffSizeBytes <= 0 {
		return fmt.Errorf("max diff size bytes must be greater than zero")
	}
	if !isValidJiraTaskPosition(o.JiraTaskPosition) {
		return fmt.Errorf(
			"invalid jira task position: %s (must be prefix, infix, suffix, or none)",
			o.JiraTaskPosition,
		)
	}
	if !isValidJiraTaskStyle(o.JiraTaskStyle) {
		return fmt.Errorf(
			"invalid jira task style: %s (must be plain, plain-colon, brackets, or parens)",
			o.JiraTaskStyle,
		)
	}
	providers, err := normalizeProviders(o.Providers)
	if err != nil {
		return err
	}
	o.Providers = providers
	return nil
}

// normalizeProviders lowercases provider names and keeps the case of model names.
// It also splits entries at commas, because a comma-separated environment variable
// arrives as a single entry.
func normalizeProviders(requested []string) ([]string, error) {
	providers := make([]string, 0, len(requested))
	for entry := range strings.SplitSeq(strings.Join(requested, ","), ",") {
		name, model, hasModel := strings.Cut(entry, ":")
		name = strings.ToLower(strings.TrimSpace(name))
		model = strings.TrimSpace(model)
		switch {
		case !hasModel && name == "":
			continue
		case !hasModel:
			providers = append(providers, name)
		case name == "" || model == "":
			return nil, fmt.Errorf("invalid provider: %q (must be provider or provider:model)", entry)
		case name == local.ProviderName:
			return nil, fmt.Errorf("invalid provider: %q (set COMMIT_LOCAL_MODEL to choose a local model)", entry)
		default:
			providers = append(providers, name+":"+model)
		}
	}
	return providers, nil
}

func isValidJiraTaskPosition(position string) bool {
	switch modules.JiraTaskPosition(strings.ToLower(position)) {
	case "",
		modules.JiraTaskPositionNone,
		modules.JiraTaskPositionPrefix,
		modules.JiraTaskPositionInfix,
		modules.JiraTaskPositionSuffix:
		return true
	default:
		return false
	}
}

func isValidJiraTaskStyle(style string) bool {
	switch modules.JiraTaskStyle(strings.ToLower(style)) {
	case "",
		"none", // Legacy alias for plain.
		modules.JiraTaskStylePlain,
		modules.JiraTaskStylePlainColon,
		modules.JiraTaskStyleBrackets,
		modules.JiraTaskStyleParens:
		return true
	default:
		return false
	}
}
