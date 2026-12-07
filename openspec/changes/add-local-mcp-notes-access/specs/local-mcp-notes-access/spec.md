## ADDED Requirements

### Requirement: Local MCP server can be connected by Codex
The system SHALL provide a local MCP server entry point that external AI clients can launch through a stdio command. The system SHALL provide Codex setup guidance as both a `codex mcp add` command and a manual `config.toml` snippet.

#### Scenario: Codex setup command is available
- **WHEN** the user opens AI client access settings
- **THEN** the system shows a copyable `codex mcp add zhilu-notes -- ...` command that points to the local MCP server executable or main executable with `--mcp`

#### Scenario: Manual Codex config is available
- **WHEN** the user opens AI client access settings
- **THEN** the system shows a copyable `[mcp_servers.zhilu-notes]` TOML snippet with `command` and `args`

#### Scenario: MCP server starts without desktop UI
- **WHEN** Codex launches the MCP command from its configuration
- **THEN** the MCP server opens the local notes database and serves MCP requests without starting the Wails desktop window

### Requirement: MCP access mode is controlled locally
The system SHALL persist an MCP access mode with values `disabled`, `read_only`, and `read_write`. The default mode MUST be `read_only`.

#### Scenario: Default access mode
- **WHEN** the app initializes MCP settings for the first time
- **THEN** the system stores `read_only` as the MCP access mode

#### Scenario: Disabled mode blocks tools
- **WHEN** an MCP client calls a note read or write tool while access mode is `disabled`
- **THEN** the system returns an access error and does not read or modify note content

#### Scenario: Read-only mode blocks writes
- **WHEN** an MCP client calls a write tool while access mode is `read_only`
- **THEN** the system returns an access error and leaves the database unchanged

#### Scenario: Read-write mode allows guarded writes
- **WHEN** an MCP client calls a valid write tool while access mode is `read_write`
- **THEN** the system performs the requested service-layer operation and records an audit event

### Requirement: MCP read tools expose compact note context
The system SHALL expose MCP read tools for searching notes, reading a note, listing notebooks, and listing tags. List and search responses MUST return compact metadata and snippets rather than full note bodies.

#### Scenario: Search notes
- **WHEN** an MCP client calls `notes.search_notes` with search text and optional notebook, tag, archived, or status filters
- **THEN** the system returns matching note IDs, titles, notebook IDs, tag summaries, updated timestamps, and short snippets

#### Scenario: Read one note
- **WHEN** an MCP client calls `notes.get_note` with an existing note ID
- **THEN** the system returns the note title, content, notebook ID, tags, status, archived state, word count, and updated timestamp

#### Scenario: List notebooks
- **WHEN** an MCP client calls `notes.list_notebooks`
- **THEN** the system returns notebook IDs, names, colors, sort order, and note counts when available

#### Scenario: List tags
- **WHEN** an MCP client calls `notes.list_tags`
- **THEN** the system returns tag IDs, names, colors, and usage counts when available

### Requirement: MCP resources expose stable note URIs
The system SHALL expose MCP resources for notebooks, individual notes, and search result views using stable `notes://` URIs.

#### Scenario: Notebook resource
- **WHEN** an MCP client reads `notes://notebooks`
- **THEN** the system returns the current notebook list as structured content

#### Scenario: Individual note resource
- **WHEN** an MCP client reads `notes://notes/{id}` for an existing note
- **THEN** the system returns the same note payload as `notes.get_note`

#### Scenario: Search resource
- **WHEN** an MCP client reads a search resource with query parameters
- **THEN** the system returns compact search results matching those parameters

### Requirement: MCP write tools use application services
The system SHALL expose guarded MCP write tools for creating notes, updating notes, patching note content, assigning tags, and archiving notes. The tools MUST call the existing application services rather than directly modifying SQLite tables.

#### Scenario: Create note
- **WHEN** an MCP client calls `notes.create_note` with a title, content, and optional notebook ID while access mode is `read_write`
- **THEN** the system creates the note through `NoteService` and returns the created note metadata

#### Scenario: Update note
- **WHEN** an MCP client calls `notes.update_note` with a note ID, update fields, and a valid expected update marker while access mode is `read_write`
- **THEN** the system updates the note through `NoteService` and returns the updated note metadata

#### Scenario: Assign tag
- **WHEN** an MCP client calls `notes.assign_tag` with an existing note ID and tag ID while access mode is `read_write`
- **THEN** the system updates the note-tag association through `TagService`

#### Scenario: Archive note
- **WHEN** an MCP client calls `notes.archive_note` with an existing note ID while access mode is `read_write`
- **THEN** the system archives the note through `NoteService`

### Requirement: Existing note writes are conflict protected
The system SHALL require an expected update marker for MCP tools that modify an existing note. If the current note has changed since the marker was captured, the system MUST reject the write with a conflict response.

#### Scenario: Matching update marker
- **WHEN** an MCP client updates an existing note with `expectedUpdatedAt` equal to the current note updated timestamp
- **THEN** the system applies the update

#### Scenario: Stale update marker
- **WHEN** an MCP client updates an existing note with `expectedUpdatedAt` that differs from the current note updated timestamp
- **THEN** the system rejects the update and returns the current note ID, title, and updated timestamp

#### Scenario: Missing update marker
- **WHEN** an MCP client calls an existing-note write tool without an expected update marker
- **THEN** the system rejects the update with a validation error

### Requirement: Content patching is exact and constrained
The system SHALL provide a content patch tool that replaces exact text in a note only when the target text appears exactly once.

#### Scenario: Unique patch target
- **WHEN** an MCP client calls `notes.patch_note_content` with `oldText` that appears exactly once in the note content
- **THEN** the system replaces that occurrence with `newText` and returns the updated note metadata

#### Scenario: Missing patch target
- **WHEN** an MCP client calls `notes.patch_note_content` with `oldText` that does not appear in the note content
- **THEN** the system rejects the patch and leaves the note unchanged

#### Scenario: Ambiguous patch target
- **WHEN** an MCP client calls `notes.patch_note_content` with `oldText` that appears more than once in the note content
- **THEN** the system rejects the patch and leaves the note unchanged

### Requirement: AI write operations are audited
The system SHALL record an audit event for every MCP write attempt, including both successful and rejected writes.

#### Scenario: Successful write audit
- **WHEN** an MCP write tool succeeds
- **THEN** the system records timestamp, tool name, target note ID when applicable, summary, result status, and client label when provided

#### Scenario: Rejected write audit
- **WHEN** an MCP write tool is rejected because of access mode, validation, or conflict
- **THEN** the system records timestamp, tool name, target note ID when available, summary, rejection reason, and client label when provided

#### Scenario: Audit visibility
- **WHEN** the user opens AI client access settings
- **THEN** the system displays the most recent MCP write audit events

### Requirement: Destructive note deletion is not exposed through MCP
The system MUST NOT expose MCP tools for permanent delete, empty trash, or unrestricted bulk rewrite in the first release.

#### Scenario: Tool list excludes destructive tools
- **WHEN** an MCP client lists available tools
- **THEN** the system does not include tools for permanent note deletion, emptying trash, or bulk rewriting all notes

#### Scenario: Unknown destructive tool call
- **WHEN** an MCP client calls an unsupported destructive tool name
- **THEN** the system returns an unknown tool error and leaves the database unchanged
