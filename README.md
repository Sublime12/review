# Local Code Review

A local, GitHub PR-style code review tool that runs completely offline as a **single Go binary**.

Built specifically for AI coding agent workflows (Antigravity, Claude Code, Cursor, Codex, local CLI agents, and API providers). Review code modifications locally with IDE-grade LSP symbol inspection, ask a connected coding agent inline questions on any line, attach structured review comments, and forward or export feedback cleanly with file paths, line numbers, and code context.

![Main review interface showing dynamic project title, file explorer tree, Neovim-style block cursor, and LSP Symbol Inspector popover](docs/images/review-main-lsp-cursor.png)

---

## Features

### Direct Agent Harness & Connected Sessions (`agy` / `claude`)
- **Connected Local Sessions:** Automatically discovers active local Antigravity (`agy`) and Claude Code (`claude`) sessions and forwards prompts directly via `agy --resume <id> -p <prompt>` or `claude --resume <id> -p`.
- **Flexible Agent Backends:** Switch between **Connected Session (`agy` / `claude`)**, **Anthropic API**, **OpenAI-compatible API**, or any **Local CLI Command** (with optional `{{prompt}}` placeholder) from the in-app **Settings** panel.
- **Review-Aware Agent Chat:** Open the resizable **Agent Chat** modal to discuss the current diff, include your saved review comments with one click, and manage discovered sessions in a resizable Connected Sessions bar.

![Agent Chat modal with discovered agy and claude Connected Sessions and formatted conversation](docs/images/agent-chat-sessions.png)

### Inline Ask Agent Q&A
- **Ask Directly on Any Code Line:** Click any line number in Unified, Split, or Full Codebase view, type a question, and click **Ask Agent** (or press `Shift+Enter`).
- **Automatic Code Context:** Sends the file path, line number, and surrounding code lines to your connected agent and renders a formatted inline Q&A thread (including inline code and fenced code blocks) directly below the line.
- **Keeps Review Feedback Clean:** Inline Q&A threads support **Follow up**, **Copy**, and **Dismiss** without polluting your review comments or `.review.md` export.

![Inline Ask Agent Q&A card rendered below a diff line with formatted code block reply](docs/images/inline-agent-qa.png)

### Multi-Language LSP Client & Neovim Shortcuts
- **Pure-Go LSP Integration:** Connects to installed language servers discovered on `$PATH`, Neovim's Mason `bin` directory, or custom definitions in `REVIEW_LSP_CONFIG`.
- **Automatic Background Warmup:** Detects languages present in the repository and warms up available language servers automatically in the background, with live status inspection via the top-bar **LSP** indicator.
- **Neovim-Style Code Cursor & Navigation:** Click any code line to place a high-contrast block cursor and move seamlessly across lines and files with the `Arrow` keys. Press `K` for hover/type info in a wide auto-sized Symbol Inspector popover, `gd` to jump to definition with automatic cursor placement, `gP` to peek definitions inline, `gy` (or `gD`) for type definitions, `Ctrl+O` / browser Back to return to previous jumps, and `Esc` to dismiss.

### Local Multi-Project Session Database
- **Zero-CGO Persistent Store:** Automatically saves review sessions, comments, and viewed-file progress across restarts in `~/.config/review/sessions.json` (or `$REVIEW_CONFIG_DIR/review/sessions.json`).
- **Multi-Project Sessions Modal:** Create, switch, rename, and delete sessions for the current repository, and inspect read-only comment summaries from other repositories in a vertically resizable **Review Sessions** modal.

![Review Sessions modal displaying Current Project and Other Projects saved sessions](docs/images/review-sessions-modal.png)

### Responsive Decluttered UI & Diff Workflows
- **Adaptive Single-Row Top Bar:** Dynamic project title (`<repo-name>`), current git branch badge, and a clean single-row control bar that adapts cleanly across wide desktop, laptop, half-screen, and narrow viewports.
- **Changed Files Tree Explorer:** Collapsible, draggable-width sidebar with directory hierarchy, file status badges (`A`, `M`, `D`, `R`), additions/deletions stats (`+N / -N`), viewed progress bar, and real-time substring or regex file filtering with **Select** / **Hide** modes.
- **GitHub-Style Hunk Expansion & Long-Line Wrapping:** Vertically stacked expand-down and expand-up context controls between hunks, top/bottom file expansion, selectable default context sizes (3, 10, 25, 50 lines), dark-theme scrollbars, and toggleable long-line wrapping across Unified, Split, and Codebase views.
- **Viewed Progress & Auto-Advance:** Marking a file as **Viewed** collapses it cleanly and advances to the next file, with 1:1 file order synchronization between the sidebar tree and diff view.
- **Inline, File & Project-Wide Commenting:** Click any line number to attach review comments (`Ctrl+Enter` to save), edit comments in place, add file-level or project/architecture notes, or open the **Comments** modal to filter, jump to any line, preview the exported prompt, or clear feedback.
- **Git Ref Comparison & Full Codebase Review:** Compare working tree changes against any branch or commit (`-ref` flag or live top-bar input with clear git error reporting), or browse the entire repository source tree without a diff (`review -codebase` or `Full Codebase` mode).
- **Navigable URLs & Browser History:** Mode, git ref, active file, and cursor line/column stay synced in the URL (`/?mode=...&file=...&line=...`), enabling deep-linking and browser Back/Forward navigation across files and LSP definition jumps.
- **Bug & Improvement Feedback Log:** Click **Feedback** in the top bar to record bug reports or improvement ideas into a local Markdown log outside the git repository (`~/.config/review/feedback.md`).
- **Universal Syntax Highlighting & Zero Runtime Dependencies:** Includes fallback syntax highlighting for languages outside standard Highlight.js (Zig, Odin, V, Nim, Gleam, etc.). All web assets (`Alpine.js`, `diff2html`, dark themes) are embedded in the single Go binary via `//go:embed`.

---

## Keyboard Shortcuts

| Shortcut | Action |
| --- | --- |
| `j` / `k` | Next / previous file |
| `v` | Toggle current file Viewed (and open next) |
| `/` | Focus file filter |
| `c` | Open / close All Comments modal |
| `w` | Toggle long-line wrapping |
| `Click` / `Arrow` keys | Place and move visible code cursor (crosses file boundaries) |
| `K` | LSP hover / type info at cursor or hovered symbol |
| `gd` | LSP go to definition (with cursor placement) |
| `gP` | LSP peek definition in popover |
| `gy` / `gD` | LSP go to type definition |
| `Ctrl+O` / `Ctrl+Shift+O` | Jump back / forward across cursor and definition history |
| `Alt+Click` / `Ctrl+Click` | Inspect symbol with LSP |
| `Ctrl+Enter` | Save active review comment or send Agent Chat message |
| `Shift+Enter` | Ask connected agent from inline line composer |
| `?` | Show / hide keyboard shortcuts modal |
| `Esc` | Close active dialog, LSP popover, code cursor, or editor |

---

## Quick Start

### Installation

Clone and build the binary:

```bash
git clone https://github.com/Sublime12/local_code_review.git
cd local_code_review
make all # builds review and review-e2e
```

Move `review` to your `$PATH` (e.g. `~/.local/bin` or `/usr/local/bin`):

```bash
mv review ~/.local/bin/
```

### Usage

Run inside any git repository:

```bash
review
```

The review server tries port `8000` by default (falling back sequentially to `8001`, `8002`, etc. if occupied) and prints the access URL.

#### CLI Flags

```bash
# Run starting from a specific port (0 for an OS-assigned free port)
review -port 8080

# Open your browser automatically on startup
review --browser

# Compare working tree against a specific git ref or branch
review -ref main
review -ref HEAD~1

# Review the full codebase without a git diff
review -codebase
```

#### Configuration & Environment Variables

Preferences (`config.json`), persistent review sessions (`sessions.json`), and feedback logs (`feedback.md`) are stored in your OS user config directory (`~/.config/review/` on Linux, `~/Library/Application Support/review/` on macOS, `%AppData%\review\` on Windows) without polluting your repository.

- `REVIEW_CONFIG_DIR`: Override the base directory used for `config.json`, `sessions.json`, and `feedback.md`.
- `REVIEW_LSP_CONFIG`: Provide custom LSP server mappings as JSON or a path to a JSON config file.

---

## The AI Agent Review Loop

1. **Ask your agent** to implement a feature or refactor code.
2. **Launch review:**
   ```bash
   review
   ```
3. **Inspect, Ask & Comment:**
   - Click any symbol and press `K` / `gd` / `gP` / `gy` to inspect types and definitions via LSP.
   - Click any line number and press `Shift+Enter` (**Ask Agent**) to clarify implementation details inline.
   - Type review feedback and press `Ctrl+Enter` (or click **Add Comment**) to queue actionable changes.
4. **Send or Export:** Forward comments directly inside **Agent Chat** (via a connected `agy` / `claude` session or API/CLI provider), click **Copy for Agent**, or click **Save to .review.md**.
5. **Generated prompt format:**

```text
review: you should do this per example instead of doing this
file_path/a/b/c.js:89
87 content
88 content
89 content
90 content
91 content
```

---

## Tech Stack

- **Backend & CLI:** Go 1.22+ (`net/http`, `os/exec`, `//go:embed`, pure-Go JSON-RPC LSP client)
- **Frontend State:** [Alpine.js v3](https://alpinejs.dev/)
- **Diff Engine:** [diff2html](https://diff2html.xyz/)
- **Styling:** Custom GitHub Dark theme

---

## Running Tests

### Unit Tests
```bash
make test
# or: go test -count=1 . ./git ./lsp ./server -v
```

### Playwright E2E Functional Tests (Pure Go, Zero npm)
Run the full browser automation suite directly using standard Go:
```bash
make test-e2e
# or: make review-e2e && ./review-e2e -test.v
```

---

## License

MIT
