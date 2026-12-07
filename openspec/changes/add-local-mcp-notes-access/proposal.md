## Why

Users want external AI clients such as Codex to manage and edit local notes without moving note data to a cloud service. A local MCP server gives AI clients a standard, explicit integration point while keeping storage local and preserving the app's existing service-layer validation.

## What Changes

- Add a local MCP server entry point for the notes application, optimized first for stdio-based clients such as Codex.
- Expose read tools for searching notes, reading note content, listing notebooks, and listing tags.
- Expose guarded write tools for creating notes, updating note metadata/content, patching note content, assigning tags, and archiving notes.
- Add an "AI client access" settings surface that explains Codex connection commands and shows the current access mode.
- Add local permission modes so MCP starts read-only by default and write access must be explicitly enabled.
- Add audit records for AI-initiated write operations.
- Keep destructive operations such as permanent delete and empty trash outside the first MCP surface.
- Leave the existing Wails UI data path intact; MCP reuses backend services instead of becoming a separate database API.

## Capabilities

### New Capabilities

- `local-mcp-notes-access`: Local MCP server access for external AI clients, including Codex connection guidance, safe note read/write tools, permission controls, and audit visibility.

### Modified Capabilities

None.

## Impact

- Adds a new Go MCP adapter/entry point beside the existing Wails application startup.
- Reuses existing `internal/services` and `internal/storage` boundaries for note, notebook, tag, and search operations.
- Adds a small persisted settings/audit surface for MCP access mode and AI write history.
- Adds frontend settings UI for enabling MCP access and copying Codex setup commands.
- Adds tests for tool schemas, read behavior, write guard behavior, optimistic update protection, and audit logging.
- May add a Go MCP SDK dependency if it is compatible with the project; otherwise the adapter should isolate protocol handling behind a narrow package boundary.
