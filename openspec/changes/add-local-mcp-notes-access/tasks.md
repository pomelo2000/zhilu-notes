## 1. Storage and Service Foundations

- [x] 1.1 Add persisted MCP access settings with default `read_only` mode and migration coverage.
- [x] 1.2 Add persisted MCP audit events with fields for timestamp, client label, tool name, target note ID, summary, result status, and rejection reason.
- [x] 1.3 Add repository methods for reading/updating MCP settings and creating/listing recent audit events.
- [x] 1.4 Add a backend service for MCP settings and audit data, including Wails-safe DTOs.
- [x] 1.5 Add tests for default settings initialization, access mode updates, and recent audit event listing.

## 2. MCP Adapter

- [x] 2.1 Create `internal/mcp` with a server adapter that accepts a services container and registers tools/resources behind one package boundary.
- [x] 2.2 Decide whether to use the Go MCP SDK or an isolated protocol adapter after a compatibility spike, keeping the rest of the app behind the same `internal/mcp` interface.
- [x] 2.3 Implement access-mode enforcement for disabled, read-only, and read-write modes.
- [x] 2.4 Implement compact response DTOs for note search results, full note reads, notebooks, tags, and MCP errors.
- [x] 2.5 Add adapter tests for disabled mode, read-only write rejection, and read-write validation flow.

## 3. Read Tools and Resources

- [x] 3.1 Implement `notes.search_notes` using `SearchService.Query` and compact snippets.
- [x] 3.2 Implement `notes.get_note` using `NoteService.Get`.
- [x] 3.3 Implement `notes.list_notebooks` using `NotebookService.List` plus note counts when available.
- [x] 3.4 Implement `notes.list_tags` using `TagService.List` plus usage counts when available.
- [x] 3.5 Implement resources for `notes://notebooks`, `notes://notes/{id}`, and search result URIs.
- [x] 3.6 Add tests for each read tool and resource using an in-memory or temporary SQLite database.

## 4. Guarded Write Tools

- [x] 4.1 Implement `notes.create_note` through `NoteService.Create` and record audit events.
- [x] 4.2 Implement `notes.update_note` through `NoteService.Update` with required `expectedUpdatedAt` conflict checks.
- [x] 4.3 Implement `notes.patch_note_content` with exact single-occurrence replacement and required `expectedUpdatedAt` conflict checks.
- [x] 4.4 Implement `notes.assign_tag` through `TagService` and record audit events.
- [x] 4.5 Implement `notes.archive_note` through `NoteService.Archive` and record audit events.
- [x] 4.6 Add tests for successful writes, read-only rejection, missing update markers, stale update markers, missing patch targets, and ambiguous patch targets.
- [x] 4.7 Verify MCP tool listing excludes permanent delete, empty trash, and unrestricted bulk rewrite tools.

## 5. MCP Entry Point and Packaging

- [x] 5.1 Add a stdio MCP entry point as either `cmd/notes-mcp` or `notes.exe --mcp`.
- [x] 5.2 Reuse existing database startup logic so the MCP process opens the same local SQLite database as the desktop app.
- [x] 5.3 Ensure the MCP entry point does not start the Wails desktop window.
- [x] 5.4 Add a lightweight startup/status tool or resource so clients can detect database readiness and access mode.
- [x] 5.5 Update build scripts or packaging notes so release builds include the MCP entry point.

## 6. AI Client Access UI

- [x] 6.1 Add Wails bindings for MCP access settings, access mode updates, setup command data, and recent audit events.
- [x] 6.2 Add an AI client access settings surface reachable from the existing app shell.
- [x] 6.3 Show current MCP access mode and allow switching between disabled, read-only, and read-write.
- [x] 6.4 Show copyable Codex `codex mcp add zhilu-notes -- ...` command.
- [x] 6.5 Show copyable manual `[mcp_servers.zhilu-notes]` TOML snippet.
- [x] 6.6 Show recent MCP write audit events.
- [x] 6.7 Add frontend tests for access mode rendering, copy text generation, and audit event display.

## 7. Documentation and Verification

- [x] 7.1 Document Codex setup in README with both CLI and TOML configuration examples.
- [x] 7.2 Document the default read-only behavior and how to enable write access.
- [x] 7.3 Run Go unit tests for storage, services, MCP adapter, and write conflict behavior.
- [x] 7.4 Run frontend tests for the AI client access UI.
- [x] 7.5 Run a local Codex connection smoke test using the generated MCP command.
- [x] 7.6 Run a Wails desktop launch verification and inspect that existing note workflows still work.
