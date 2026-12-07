## Context

The app is a local-first Wails desktop notes application. The frontend currently talks to Go services through Wails bindings, and the backend stores notes, notebooks, tags, search indexes, and insight data in SQLite through `internal/services` and `internal/storage`.

The new integration target is external AI clients such as Codex. Codex can launch local MCP servers through stdio commands, and can also connect to streamable HTTP MCP servers. The first implementation should favor stdio because it avoids port management, local HTTP authentication, and long-running server lifecycle problems.

The MCP server is a second application boundary, not a replacement for Wails bindings. It must reuse the same service layer that the UI uses so validation, search refresh, insight refresh, soft deletion, and tag behavior remain consistent.

## Goals / Non-Goals

**Goals:**

- Let Codex and similar AI clients connect to the notes app as a local MCP server.
- Provide a copyable Codex setup command and config snippet from the app UI.
- Expose safe read tools for note discovery and context retrieval.
- Expose guarded write tools for creating and editing notes after the user enables write access.
- Keep MCP read/write behavior local to the user's machine and backed by the same SQLite database as the desktop app.
- Record AI-initiated writes in an audit log visible from the app.
- Protect note updates from accidental overwrites with optimistic update checks.

**Non-Goals:**

- No cloud sync, remote account integration, or hosted MCP service.
- No external model API integration inside the notes app.
- No destructive MCP tools for permanent delete, empty trash, or bulk rewrite in the first release.
- No multi-user permission system.
- No HTTP MCP transport in the MVP unless stdio proves insufficient.
- No direct SQL access from MCP tools.

## Decisions

### Use a stdio MCP server first

The MVP will expose a local stdio MCP server through either a dedicated `notes-mcp` binary or the main executable with a `--mcp` flag. The product-facing setup path will show Codex commands such as:

```powershell
codex mcp add zhilu-notes -- "C:\Program Files\Zhilu Notes\notes.exe" --mcp
```

For development builds, the command can point at the repo build output:

```powershell
codex mcp add zhilu-notes -- "D:\project\golangproject\notes\notes-mcp.exe"
```

Alternative considered: local HTTP MCP at `http://127.0.0.1:<port>/mcp`. This is useful later for clients that prefer URLs, but it adds token handling, port conflicts, and server lifecycle work. It should be treated as a phase-two transport.

### Put MCP behavior behind `internal/mcp`

Create an MCP adapter package responsible for protocol registration, tool schemas, permission checks, request validation, response shaping, and audit calls. The adapter will depend on existing services rather than the repository directly.

Proposed boundary:

```text
cmd/notes-mcp or main --mcp
  -> internal/mcp.Server
  -> internal/services.Container
  -> internal/services.*
  -> internal/storage.Repository
  -> SQLite
```

This keeps protocol code isolated and prevents MCP-specific request formats from leaking into UI stores or repository methods.

### Reuse existing services for data changes

MCP tools will call `NoteService`, `NotebookService`, `TagService`, and `SearchService`. When a service lacks a safe operation needed by MCP, add a small service method rather than using repository internals from the MCP adapter.

Examples:

- `notes.search_notes` maps to `SearchService.Query`.
- `notes.get_note` maps to `NoteService.Get`.
- `notes.create_note` maps to `NoteService.Create`.
- `notes.update_note` maps to `NoteService.Update`.
- `notes.assign_tag` maps to `TagService.Assign`.

This preserves search and insight refresh behavior already triggered by note saves.

### Default to read-only access

The app will store an MCP access mode:

- `disabled`: MCP server refuses all note operations except a status response.
- `read_only`: read tools work; write tools return an access error.
- `read_write`: guarded write tools work.

The default mode is `read_only` for installed builds and test fixtures. The settings UI must make write access explicit. If the user never opens the app settings, Codex can still connect for read/search context but cannot edit content.

### Use optimistic update checks for edits

Write tools that modify an existing note must accept the note ID plus an expected update marker. The marker can initially be `expectedUpdatedAt` from the note DTO. If the current note changed since the AI read it, the tool returns a conflict with the current note metadata instead of overwriting it.

This is especially important because the desktop UI and Codex can both be active at the same time.

### Prefer patch-style content updates

The MVP should support both full-note update and constrained content patching:

- `notes.update_note`: replace title/content/notebook/status fields for straightforward saves.
- `notes.patch_note_content`: apply a targeted replacement to note content using an exact `oldText` plus `newText`.

If `oldText` is missing or appears more than once, the patch tool returns a validation error and asks the client to fetch the note again or use a more specific patch. This prevents broad accidental rewrites.

### Store MCP settings and audit data locally

Add small domain/storage models for MCP configuration and audit events. The audit log should record:

- timestamp
- client label when provided
- tool name
- target note ID when applicable
- action summary
- success or failure

The first version does not need a full event browser. A compact settings panel showing recent events is enough.

### Keep Codex setup visible in the UI

Add an "AI client access" settings surface that shows:

- current MCP access mode
- detected/expected executable command
- copyable `codex mcp add` command
- copyable `config.toml` snippet
- recent AI write events

The UI should follow existing app styling and the project rule that text inputs must not gain a visible border, outline, or shadow only because they are focused.

## Risks / Trade-offs

- MCP SDK compatibility changes -> Keep protocol code behind `internal/mcp` so replacing the SDK or a hand-rolled adapter does not affect services.
- AI overwrites user edits -> Require optimistic update markers for existing note writes.
- User enables write access without understanding scope -> Keep default read-only, label write access clearly, and avoid destructive tools in the MVP.
- Codex config differs across installed versions -> Provide both `codex mcp add` and manual TOML snippets.
- Stdio server cannot be discovered by URL-only clients -> Defer HTTP transport as a later additive feature.
- Long note content may exceed client context budgets -> Search/list tools return compact snippets; full content requires `notes.get_note`.

## Migration Plan

1. Add MCP settings and audit models to database migration.
2. Add `internal/mcp` server adapter with read-only tools and tests.
3. Add guarded write tools, optimistic update checks, and audit writes.
4. Add executable entry point for stdio MCP.
5. Bind MCP settings/audit service into Wails for the settings UI.
6. Add the AI client access UI with Codex command/config snippets.
7. Document Codex setup in README.

Rollback is additive: disable or remove the MCP entry point and leave existing Wails UI behavior unchanged. If database columns/tables have been migrated, they can remain unused without affecting note workflows.

## Open Questions

- Whether the release package should ship a separate `notes-mcp.exe` or use the main app executable with `--mcp`.
- Whether read-only MCP should be available when the desktop app is closed; the recommended design allows it because the MCP server opens the same local SQLite database directly through existing startup code.
- Whether HTTP MCP should be included immediately for URL-style clients; current recommendation is to defer it.
