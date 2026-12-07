## 1. Project Setup

- [x] 1.1 Scaffold or convert the repository into a Wails app while preserving the Go module identity.
- [x] 1.2 Add Go dependencies for Wails, Gorm, SQLite, and optional Gin debug support.
- [x] 1.3 Add frontend dependencies for Vue 3, TypeScript, Tailwind, Pinia, and test tooling.
- [x] 1.4 Configure generated runtime data and build output paths to stay out of source control.
- [x] 1.5 Replace the starter `main.go` with Wails startup, service registration, and window constraints.

## 2. Persistence Layer

- [x] 2.1 Define Gorm models for notebooks, notes, tags, note-tag joins, extracted tasks, and note relations.
- [x] 2.2 Implement database initialization, app data path resolution, and migration execution.
- [x] 2.3 Seed default notebooks and sample workspace data only when the database is empty.
- [x] 2.4 Implement repository methods for notebook CRUD, note CRUD, tags, tasks, relations, and counts.
- [x] 2.5 Add backend tests for migrations, note persistence, notebook handling, tag relationships, and count updates.

## 3. Backend Services

- [x] 3.1 Implement `AppService` for app status, search capability, save status, and local storage information.
- [x] 3.2 Implement `NotebookService` for notebook creation, renaming, deletion handling, sorting, and listing.
- [x] 3.3 Implement `NoteService` for create, read, update, archive, star, delete, and paged list operations.
- [x] 3.4 Implement `TagService` for tag creation, assignment, removal, and usage statistics.
- [x] 3.5 Add Wails bindings for all primary services and verify frontend type generation.
- [x] 3.6 Implement optional disabled-by-default Gin debug endpoints for local health and debug inspection.

## 4. Search

- [x] 4.1 Implement startup detection for SQLite FTS5 support.
- [x] 4.2 Implement FTS-backed title and body indexing when FTS5 is available.
- [x] 4.3 Implement normalized fallback search when FTS5 is unavailable.
- [x] 4.4 Implement global search, notebook-scoped search, tag/status filters, ranking, and empty-query behavior.
- [x] 4.5 Add backend tests for FTS detection, fallback search, index updates, archived-note exclusion, and result ranking.

## 5. Local Insights

- [x] 5.1 Implement deterministic summary generation from title, leading paragraphs, and frequent terms.
- [x] 5.2 Implement task extraction from Markdown task markers and configured action trigger phrases.
- [x] 5.3 Implement related-note scoring using title terms, tags, body keywords, notebook proximity, and recency.
- [x] 5.4 Trigger insight refresh after note saves without blocking editor persistence.
- [x] 5.5 Implement `InsightService` responses for summary, extracted tasks, related notes, relation graph data, and refresh status.
- [x] 5.6 Add backend tests for summary generation, task extraction, related-note scoring, refresh failure handling, and action-plan refresh.

## 6. Frontend Workspace

- [x] 6.1 Configure Tailwind tokens and base styles to match the Figma color, typography, radius, and spacing direction.
- [x] 6.2 Build the title bar with app identity, global search entry, local save status, and avatar placeholder.
- [x] 6.3 Build the global rail with navigational icons, selected state, and desktop hover/focus states.
- [x] 6.4 Build the knowledge sidebar with new note action, system views, notebooks, tags, and storage usage.
- [x] 6.5 Build the note list panel with scoped search, filters, note rows, selected state, tags, and timestamps.
- [x] 6.6 Build the editor workspace with title editing, Markdown-oriented body editing, formatting toolbar, and save state.
- [x] 6.7 Build the AI context panel with summary, related notes, extracted tasks, action-plan refresh, and mini relation graph.
- [x] 6.8 Implement Pinia stores for workspace, notes, taxonomy, and insights.
- [x] 6.9 Wire Wails service calls into stores, including loading, error, retry, and optimistic save states.
- [x] 6.10 Implement Ctrl/Cmd+N and Ctrl/Cmd+K shortcuts.

## 7. Integration and Verification

- [x] 7.1 Connect startup loading so notebooks, tags, counts, note list, selected note, and insight panel hydrate from SQLite.
- [x] 7.2 Verify create, edit, autosave, archive/delete, star, notebook switching, tag assignment, search, and insight refresh in the desktop app.
- [x] 7.3 Add frontend tests for note list filtering, autosave status, shortcut behavior, and context panel rendering.
- [x] 7.4 Run Go unit tests and frontend tests.
- [ ] 7.5 Run a Wails desktop launch verification and inspect the UI against the Figma screenshot.
- [x] 7.6 Document run, test, and development commands in the project README.
