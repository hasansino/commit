package commit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/hasansino/commit/pkg/commit/models"
	"github.com/hasansino/commit/pkg/commit/modules"
	"github.com/hasansino/commit/pkg/commit/ui"
)

const (
	defaultRepoPath      = "."
	mergeCommitMessage   = "chore(git): resolve conflicts with upstream branch"
	initialCommitMessage = "chore(git): initial commit"
)

type Service struct {
	logger    *slog.Logger
	settings  *Settings
	gitOps    gitOperationsAccessor
	aiService aiServiceAccessor
	modules   []moduleAccessor
}

func NewCommitService(settings *Settings, opts ...Option) (*Service, error) {
	if err := settings.Validate(); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}

	svc := &Service{
		settings: settings,
		modules:  make([]moduleAccessor, 0),
	}

	for _, opt := range opts {
		opt(svc)
	}

	if svc.logger == nil {
		svc.logger = slog.New(slog.DiscardHandler)
	}

	git, err := newGitOperations(defaultRepoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize git operations: %w", err)
	}

	svc.gitOps = git
	svc.aiService, err = newAIService(svc.logger, settings.Timeout, settings.Providers)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize AI service: %w", err)
	}

	// Parse Jira task position
	var jiraPosition modules.JiraTaskPosition
	switch strings.ToLower(settings.JiraTaskPosition) {
	case string(modules.JiraTaskPositionPrefix):
		jiraPosition = modules.JiraTaskPositionPrefix
	case string(modules.JiraTaskPositionInfix):
		jiraPosition = modules.JiraTaskPositionInfix
	case string(modules.JiraTaskPositionSuffix):
		jiraPosition = modules.JiraTaskPositionSuffix
	default:
		jiraPosition = modules.JiraTaskPositionNone
	}

	// Parse Jira task style
	var jiraStyle modules.JiraTaskStyle
	switch strings.ToLower(settings.JiraTaskStyle) {
	case string(modules.JiraTaskStyleBrackets):
		jiraStyle = modules.JiraTaskStyleBrackets
	case string(modules.JiraTaskStyleParens):
		jiraStyle = modules.JiraTaskStyleParens
	case string(modules.JiraTaskStylePlainColon):
		jiraStyle = modules.JiraTaskStylePlainColon
	case "", "none", string(modules.JiraTaskStylePlain):
		jiraStyle = modules.JiraTaskStylePlain
	default:
		jiraStyle = modules.JiraTaskStylePlain
	}

	svc.modules = append(svc.modules, modules.NewJIRATaskDetector(jiraPosition, jiraStyle))

	return svc, nil
}

func (s *Service) Execute(ctx context.Context) (retErr error) {
	if s.aiService.NumProviders() == 0 {
		s.logger.WarnContext(ctx, "No providers configured")
		return fmt.Errorf("no api keys found in environment")
	}

	if !s.gitOps.IsGitRepository(ctx) {
		return fmt.Errorf("not a git repository")
	}

	repoStateStr, err := s.gitOps.GetRepoState(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get repository state", "error", err)
		return fmt.Errorf("failed to get repository state: %w", err)
	}

	merging := repoStateStr == RepoStateMerging
	if repoStateStr != RepoStateNormal && !merging {
		s.logger.ErrorContext(ctx, "Repository not in acceptable state", "state", repoStateStr)
		return fmt.Errorf("repository is in %s state, cannot create commit", repoStateStr)
	}

	hasConflicts, _, err := s.gitOps.HasConflicts(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check for conflicts", "error", err)
		return fmt.Errorf("failed to check for conflicts: %w", err)
	}

	if hasConflicts {
		s.logger.ErrorContext(ctx, "Unresolved conflicts detected")
		return fmt.Errorf("unresolved conflicts detected")
	}

	s.logger.DebugContext(ctx, "Preparing staged files...")

	staging, err := s.gitOps.BeginStaging(
		ctx,
		s.settings.ExcludePatterns,
		s.settings.IncludePatterns,
		s.settings.UseGlobalGitignore,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to prepare staged files", "error", err)
		return fmt.Errorf("failed to prepare staged files: %w", err)
	}
	if staging == nil {
		return fmt.Errorf("failed to prepare staged files: staging session is nil")
	}

	defer func() {
		if err := s.gitOps.FinishStaging(staging); err != nil {
			finishErr := fmt.Errorf("failed to finalize staging: %w", err)
			s.logger.ErrorContext(ctx, "Failed to finalize staging", "error", err)
			retErr = errors.Join(retErr, finishErr)
		}
	}()

	if staging.IsMerge() != merging {
		return fmt.Errorf("repository state changed while preparing the commit; rerun the command")
	}

	if staging.UsesExistingStaging() &&
		(len(s.settings.ExcludePatterns) > 0 ||
			len(s.settings.IncludePatterns) > 0) {
		s.logger.WarnContext(
			ctx,
			"Using existing staged changes; include and exclude settings were not applied",
		)
	}

	if !merging && len(staging.Files) == 0 {
		s.logger.WarnContext(ctx, "No files to commit")
		return nil
	}

	branch, err := s.gitOps.GetCurrentBranch(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get current branch", "error", err)
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	var messages map[string]string
	switch {
	case merging:
		s.logger.InfoContext(ctx, "Concluding merge, AI providers are not used")
		messages = map[string]string{ui.ProviderBuiltin: mergeCommitMessage}
	case staging.IsInitial():
		s.logger.InfoContext(ctx, "Creating initial commit, AI providers are not used")
		messages = map[string]string{ui.ProviderBuiltin: initialCommitMessage}
	default:
		messages, err = s.suggestCommitMessages(ctx, staging, branch)
		if err != nil {
			return err
		}
	}

	commitMessage, err := s.selectCommitMessage(ctx, messages, branch)
	if err != nil {
		return err
	}

	if commitMessage == "" {
		return nil
	}

	if s.settings.DryRun {
		s.logger.WarnContext(ctx, "Dry run enabled, no side effects created")
		s.logger.InfoContext(ctx, "Final commit message", "message", commitMessage)
		return nil
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("commit canceled before creation: %w", err)
	}

	result, err := s.gitOps.CreateCommit(ctx, staging, commitMessage)
	committedMessage := commitMessage
	if result.Message != "" {
		committedMessage = result.Message
	}
	if err != nil {
		if result.Hash != "" {
			s.logger.ErrorContext(
				ctx,
				"Commit created with finalization error",
				"commit_message",
				committedMessage,
				"error",
				err,
			)
			return fmt.Errorf("commit created but finalization failed: %w", err)
		}
		s.logger.ErrorContext(ctx, "Failed to create commit", "error", err)
		return fmt.Errorf("failed to create commit: %w", err)
	}

	s.logger.InfoContext(
		ctx, "Commit created",
		"commit_message", committedMessage,
	)

	return s.processPostCommit(ctx, committedMessage)
}

// suggestCommitMessages asks AI providers to describe the staged diff.
func (s *Service) suggestCommitMessages(
	ctx context.Context,
	staging *models.StagingSessionState,
	branch string,
) (map[string]string, error) {
	s.logger.DebugContext(ctx, "Getting staged diff...")

	diff, err := s.gitOps.GetStagedDiff(ctx, staging, s.settings.MaxDiffSizeBytes)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get staged diff", "error", err)
		return nil, fmt.Errorf("failed to get diff: %w", err)
	}
	if strings.TrimSpace(diff) == "" {
		return nil, fmt.Errorf(
			"staged changes produced an empty diff; cannot generate a commit message",
		)
	}

	s.logger.DebugContext(ctx, "Requesting commit messages...")

	messages, err := s.aiService.GenerateCommitMessages(
		ctx,
		diff, branch, staging.Files,
		s.settings.Providers, s.settings.CustomPrompt,
		s.settings.MultiLine,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to generate commit messages", "error", err)
		return nil, fmt.Errorf("failed to generate suggestions: %w", err)
	}

	return messages, nil
}

// selectCommitMessage handles message selection and module transformations.
// An empty message with no error means interactive selection was canceled.
func (s *Service) selectCommitMessage(
	ctx context.Context,
	messages map[string]string,
	branch string,
) (string, error) {
	var commitMessage string

	if s.settings.Auto {
		commitMessage = s.getRandomMessage(messages)
		if commitMessage == "" {
			s.logger.WarnContext(ctx, "No valid suggestions available for auto-commit")
			return "", fmt.Errorf("no valid suggestions available for auto-commit")
		}
		s.logger.DebugContext(ctx, "Auto-selected commit message", "message", commitMessage)
	} else {
		s.logger.DebugContext(ctx, "Using interactive mode...")

		uiModel, err := ui.RenderInteractiveUI(
			ctx,
			messages,
			map[string]bool{
				ui.CheckboxIDDryRun:         s.settings.DryRun,
				ui.CheckboxIDPush:           !s.settings.DryRun && s.settings.Push,
				ui.CheckboxIDCreateTagMajor: !s.settings.DryRun && s.settings.Tag == "major",
				ui.CheckboxIDCreateTagMinor: !s.settings.DryRun && s.settings.Tag == "minor",
				ui.CheckboxIDCreateTagPatch: !s.settings.DryRun && s.settings.Tag == "patch",
			},
		)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				s.logger.DebugContext(ctx, "Interactive mode canceled by user")
				return "", nil
			}
			s.logger.ErrorContext(ctx, "Failed to enter interactive mode", "error", err)
			return "", fmt.Errorf("failed to run interactive ui: %w", err)
		}

		commitMessage = uiModel.GetFinalChoice()

		// override flags if user interacted with checkboxes
		s.settings.DryRun = uiModel.GetCheckboxValue(ui.CheckboxIDDryRun)
		s.settings.Push = uiModel.GetCheckboxValue(ui.CheckboxIDPush)

		s.settings.Tag = ""
		if uiModel.GetCheckboxValue(ui.CheckboxIDCreateTagMajor) {
			s.settings.Tag = "major"
		}
		if uiModel.GetCheckboxValue(ui.CheckboxIDCreateTagMinor) {
			s.settings.Tag = "minor"
		}
		if uiModel.GetCheckboxValue(ui.CheckboxIDCreateTagPatch) {
			s.settings.Tag = "patch"
		}
	}

	if len(commitMessage) == 0 {
		s.logger.WarnContext(ctx, "No commit message provided")
		return "", fmt.Errorf("no commit message provided")
	}

	for _, module := range s.modules {
		var (
			updatedMessage string
			workDone       bool
			err            error
		)

		s.logger.DebugContext(ctx, "Running module", "name", module.Name())

		updatedMessage, workDone, err = module.TransformCommitMessage(ctx, branch, commitMessage)
		if err != nil {
			s.logger.ErrorContext(
				ctx, "Failed to transform commit message",
				"module", module.Name(),
				"error", err,
			)
			continue
		}
		if !workDone {
			s.logger.DebugContext(
				ctx, "Module did not transform commit message",
				"module", module.Name(),
			)
			continue
		}

		s.logger.DebugContext(
			ctx, "Transformed commit message",
			"module", module.Name(),
			"message", updatedMessage,
		)

		// ----
		// ---- // ----
		commitMessage = updatedMessage // ---- pew pew
		// ---- // ----
		// ----
	}

	commitMessage = strings.Trim(commitMessage, "\n")
	commitMessage = strings.TrimSpace(commitMessage)

	if commitMessage == "" {
		s.logger.WarnContext(ctx, "No commit message provided")
		return "", fmt.Errorf("no commit message provided")
	}

	return commitMessage, nil
}

func (s *Service) processPostCommit(ctx context.Context, commitMessage string) error {
	if s.settings.Push {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("push canceled after commit: %w", err)
		}
		pushResult, err := s.gitOps.Push(ctx)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to push to remote", "error", err)
			return fmt.Errorf("failed to push: %w", err)
		}
		s.logger.InfoContext(
			ctx, "Successfully pushed to remote",
			"remote", pushResult.Remote,
			"branch", pushResult.Branch,
		)

		if pushResult.MergeRequestURL != "" {
			s.logger.InfoContext(ctx, "Create merge/pull request", "url", pushResult.MergeRequestURL)
		}
	}

	if s.settings.Tag != "" {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("tag creation canceled after commit: %w", err)
		}
		latestTag, err := s.gitOps.GetLatestTag(ctx)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to get latest tag", "error", err)
			return fmt.Errorf("failed to get latest tag: %w", err)
		}

		if latestTag == "" {
			s.logger.WarnContext(ctx, "No existing tags found, will create first tag")
		} else {
			s.logger.InfoContext(ctx, "Latest tag found", "tag", latestTag)
		}

		newTag, err := s.gitOps.IncrementVersion(latestTag, s.settings.Tag)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to increment version", "error", err)
			return fmt.Errorf("failed to increment version: %w", err)
		}

		if err := ctx.Err(); err != nil {
			return fmt.Errorf("tag creation canceled after commit: %w", err)
		}
		if err := s.gitOps.CreateTag(ctx, newTag, commitMessage); err != nil {
			if outcome, ok := errors.AsType[*TagCreationOutcomeError](err); ok {
				if outcome.Outcome == TagCreationCreated {
					s.logger.WarnContext(
						ctx,
						"Tag exists after incomplete creation",
						"tag",
						newTag,
						"object_id",
						outcome.ObjectID,
						"error",
						err,
					)
					return fmt.Errorf(
						"tag %s now exists after creation did not complete cleanly; inspect it before continuing: %w",
						newTag,
						err,
					)
				}
				s.logger.WarnContext(
					ctx,
					"Tag creation outcome requires inspection",
					"tag",
					newTag,
					"error",
					err,
				)
				return fmt.Errorf(
					"tag %s creation outcome requires inspection: %w",
					newTag,
					err,
				)
			}
			s.logger.ErrorContext(ctx, "Failed to create tag", "tag", newTag, "error", err)
			return fmt.Errorf("failed to create tag %s: %w", newTag, err)
		}

		s.logger.InfoContext(ctx, "Tag created", "tag", newTag)

		if s.settings.Push {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("tag push canceled after tag creation: %w", err)
			}
			remote, err := s.gitOps.PushTag(ctx, newTag)
			if err != nil {
				s.logger.ErrorContext(ctx, "Failed to push tag", "tag", newTag, "error", err)
				return fmt.Errorf("failed to push tag %s: %w", newTag, err)
			}
			s.logger.InfoContext(ctx, "Tag pushed to remote", "tag", newTag, "remote", remote)
		}
	}

	return nil
}

func (s *Service) getRandomMessage(messages map[string]string) string {
	// map provides random access, so we can just return the first message
	for _, msg := range messages {
		return msg
	}
	return ""
}
