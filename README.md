<p align="center">
<a href="https://opensource.org/licenses/MIT"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="licence"></a>
<a href="https://golang.org/"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go" alt="goversion"></a>
<a href="https://github.com/hasansino/commit/releases"><img src="https://img.shields.io/github/v/release/hasansino/commit" alt="release"></a>
</p>

# commit

Commit helper tool.

## Installation

Native Git 2.25 or newer is required.

### Homebrew

```bash
brew trust --cask hasansino/commit/commit && brew install --cask hasansino/commit/commit
```

### Go

```bash
go install github.com/hasansino/commit@latest
```

### Download Binary

Download the latest binary from the [releases page](https://github.com/hasansino/commit/releases).

## Features

### Message generation

- **Cloud or local:** Claude, OpenAI, Gemini, or a local GGUF model
- **Several models at once:** compare suggestions, e.g. two Gemini models side by side
- **Conventional Commits:** single-line or multi-line messages
- **Your prompt:** custom prompt templates and a configurable diff size limit

### Staging

- **Include or exclude** files by pattern
- **Global gitignore** support
- **Already staged changes** are committed exactly as staged

### Git workflow

- **Native signing** with your Git configuration: OpenPGP, SSH, or X.509
- **Dry run** to preview without committing
- **Push** the current branch after committing
- **Semver tags:** bump major, minor, or patch, and push the tag
- **Jira keys** from the branch name are added to the message

## Demo

![Demo](./demo.gif)

## Usage

```terminaloutput
Commit helper tool

Usage:
  commit [flags]
  commit [command]

Available Commands:
  help        Help about any command
  version     Version information

Flags:
      --auto                        Automatically select a generated message and commit without opening the UI.
      --dry-run                     Show what would be committed without committing.
      --exclude strings             Exclude patterns, when staging changes.
  -h, --help                        help for commit
      --include-only strings        Only include specific patterns, when staging changes.
      --jira-task-position string   Jira task position in commit message: prefix, infix, suffix, or none. (default "none")
      --jira-task-style string      Jira task style: brackets, parens, plain-colon, or plain. (default "plain")
      --log-level string            Logging level (debug, info, warn, error) (default "info")
      --max-diff-size-bytes int     Maximum diff size in bytes to include in prompts. (default 65536)
      --multi-line                  Use multi-line commit messages.
      --prompt string               Custom prompt template.
      --providers strings           Providers to use (claude|openai|gemini|local), optionally with a model (gemini:model). (default [claude,openai,gemini])
      --push                        Push the current branch to the same-named remote branch after committing.
      --tag string                  Create and increment semver tag part (major|minor|patch).
      --timeout duration            API timeout. (default 10s)
      --use-global-gitignore        Use global gitignore. (default true)

Use "commit [command] --help" for more information about a command.
```

All flags can also be set via environment variables, e.g. `COMMIT_AUTO=true`.

If changes are already staged, `commit` uses that exact staged set and does not apply
`--include-only`, `--exclude`, or global-gitignore filtering. When nothing is staged,
the tool stages matching changes in an owner-only private index. The repository's real
index remains untouched while providers and the interactive UI run, then is synchronized
only after native `git commit` succeeds. Dry runs, cancellation, and pre-commit failures
remove the private index without publishing its contents.

Two kinds of commits skip AI providers and use a fixed message, which still goes
through the interactive UI (or `--auto`) and Jira task detection:

- The first commit on a branch without history: `chore(git): initial commit`
- Concluding a merge after all conflicts are resolved:
  `chore(git): resolve conflicts with upstream branch`

`--include-only` and `--exclude` values are positive selectors and do not receive
implicit wildcards. A literal such as `log` matches a complete file or directory
name, not `dialog.go`; use an explicit wildcard such as `*log*` when substring
matching is intended. Patterns use `/` as the path separator, and patterns containing
`/`, such as `src/*.go`, are relative to the repository root. Leading `!` negation is
not supported for these command-line selectors. This is similar to gitignore patterns, but with some differences. See the [gitignore documentation](https://git-scm.com/docs/gitignore).

## Configuration

### Providers

`--providers` (or `COMMIT_PROVIDERS`) is a comma-separated list of providers to ask.
By default `commit` asks `claude`, `openai` and `gemini`; `local` runs only when listed.

| Provider | Required variable                                        | Default model           |
| -------- | -------------------------------------------------------- | ----------------------- |
| `claude` | `ANTHROPIC_API_KEY`                                      | `claude-haiku-5-5`      |
| `openai` | `OPENAI_API_KEY`                                         | `gpt-6-luna`            |
| `gemini` | `GEMINI_API_KEY`                                         | `gemini-3.5-flash-lite` |
| `local`  | none, see [Local GGUF model](#local-gguf-model-provider) | Qwen3.5-0.8B Q8_0       |

A cloud provider without its API key is skipped.

### Choosing models

Choose a cloud provider's model by appending it as `provider:model`. A provider
without a model uses its default model. Repeat a provider to get a suggestion from
each model:

```bash
commit --providers=gemini:gemini-3.5-flash-lite,gemini:gemini-3.8-flash,claude

# the same list from the environment
export COMMIT_PROVIDERS=gemini:gemini-3.5-flash-lite,gemini:gemini-3.8-flash,claude
```

Provider names are case-insensitive; model names are sent exactly as written. Each
suggestion is labelled with its provider and model. Slower models may need a longer
`--timeout`.

`ANTHROPIC_MODEL`, `OPENAI_MODEL` and `GEMINI_MODEL` are no longer read; use
`provider:model` instead.

The local provider does not take a model in this form: `local:<model>` is rejected.
Set `COMMIT_LOCAL_MODEL` instead, as described in
[Local GGUF model provider](#local-gguf-model-provider).

### Free usage with Gemini API

The Gemini API has a free tier, so you can use `commit` without paying for an
API subscription:

1. Sign in to [Google AI Studio](https://aistudio.google.com/apikey) with a
   Google account and create an API key. No credit card is required.
2. Export the key and limit `commit` to the Gemini provider:

   ```bash
   export GEMINI_API_KEY="your-api-key"
   export COMMIT_PROVIDERS=gemini
   commit
   ```

Notes:

- Free-tier quotas are limited per minute and per day and differ by model. See
  [Gemini API rate limits](https://ai.google.dev/gemini-api/docs/rate-limits)
  for current values. If a request fails with HTTP 429, wait for the quota to
  reset or switch to another model that has free quota, for example
  `COMMIT_PROVIDERS=gemini:<model>`.
- Free-tier responses can be slower; increase `--timeout` (for example
  `--timeout=15s`) if requests time out.
- On the free tier, Google may use submitted content, including your diffs, to
  improve its products. Review the
  [Gemini API terms](https://ai.google.dev/gemini-api/terms) before using it with
  private code.

### Local GGUF model provider

The local provider runs a GGUF model on your machine with the `llama-cli`
executable from [llama.cpp](https://github.com/ggml-org/llama.cpp). It must be
available in `PATH`; `commit` does not install or manage `llama.cpp`
(macOS/Homebrew: `brew install llama.cpp`).

The local provider is not in the default provider list. Select it on its own or
together with cloud providers:

```bash
commit --providers=local
commit --providers=local,gemini:gemini-3.8-flash
```

#### Model

- Without `COMMIT_LOCAL_MODEL`, `commit` downloads the
  [Qwen3.5-0.8B Q8_0 GGUF](https://huggingface.co/ggml-org/Qwen3.5-0.8B-GGUF)
  published by ggml-org on first use. The download is pinned to a fixed revision
  and checked against a built-in SHA-256 checksum.
- `COMMIT_LOCAL_MODEL` selects another model: the path of an existing GGUF file
  or an HTTP(S) URL to download one from. A relative path is resolved against
  the directory `commit` runs in.
- One local model can be used per run. `local:<model>` in `--providers` is
  rejected; set `COMMIT_LOCAL_MODEL` instead.
- `COMMIT_LOCAL_MODEL_SHA256` checks the model against an expected SHA-256
  checksum. Set it for a downloaded model: without it, a cached file with the
  same file name is reused without verification.

#### Downloads and cache

- Downloaded models are stored in `COMMIT_LOCAL_MODEL_CACHE_DIR`, by default
  `commit/models` in the user cache directory (`~/Library/Caches` on macOS,
  `~/.cache` on Linux, `%LocalAppData%` on Windows). A file is named after the
  last segment of its URL path and is downloaded only once.
- `COMMIT_HF_TOKEN` authenticates downloads of private models. It is sent only to
  `huggingface.co` hosts.
- Inference runs offline; the network is used only to download the model.

#### Timeout

`--timeout` limits inference only; downloading and verifying the model are not
counted. Large diffs may need a longer timeout, for example `--timeout=2m`.

#### Environment variables

| Variable                       | Purpose                                                         | Default                          |
| ------------------------------ | --------------------------------------------------------------- | -------------------------------- |
| `COMMIT_LOCAL_MODEL`           | GGUF file path or HTTP(S) URL                                   | Qwen3.5-0.8B Q8_0 download       |
| `COMMIT_LOCAL_MODEL_SHA256`    | Expected SHA-256 checksum of the model                          | Built-in for the default model   |
| `COMMIT_LOCAL_MODEL_CACHE_DIR` | Download cache directory                                        | `<user cache dir>/commit/models` |
| `COMMIT_LOCAL_CONTEXT_SIZE`    | Context window in tokens; must exceed `COMMIT_LOCAL_MAX_TOKENS` | `32768`                          |
| `COMMIT_LOCAL_MAX_TOKENS`      | Maximum generated tokens                                        | `64`                             |
| `COMMIT_HF_TOKEN`              | Hugging Face token for a private `COMMIT_LOCAL_MODEL` URL       | none                             |

The unprefixed `LOCAL_MODEL`, `LOCAL_MODEL_SHA256`, `LOCAL_MODEL_CACHE_DIR`,
`LOCAL_CONTEXT_SIZE`, `LOCAL_MAX_TOKENS` and `HF_TOKEN` are no longer read; use
the `COMMIT_` names above.

### Custom prompt

`--prompt` (or `COMMIT_PROMPT`) replaces the
[built-in prompt](pkg/commit/prompt.md) with your own text. All providers receive
the same prompt. Before sending it, `commit` replaces these placeholders:

| Placeholder | Replaced with                                                    |
| ----------- | ---------------------------------------------------------------- |
| `{diff}`    | The staged diff, limited to `--max-diff-size-bytes`              |
| `{files}`   | The staged file paths, separated by commas                       |
| `{branch}`  | The current branch name, or `HEAD` when no branch is checked out |

A diff over the size limit is shortened to excerpts from each file, with the
number of added and removed lines.

The prompt is passed as text, not as a file path. To keep it in a file, read it in
the shell:

```bash
commit --prompt="$(cat .commit-prompt.md)"
```

Example prompt:

```text
Write a conventional commit message for these changes.
Output only the message.

Branch: {branch}
Files: {files}

{diff}
```

A custom prompt replaces the built-in format rules, so `--multi-line` has no
effect. State the format you want in the prompt.
