## Context

The current repository is a minimal Go module with a starter `main.go` and an empty OpenSpec workspace. The requested product is a Wails desktop notes application using Go, Gorm, Gin, Vue, TypeScript, and Tailwind, guided by the Figma node `NRSgojJeKY4Dmi6r979TQJ/4:2`.

The target first version is a complete local-first desktop app, not a web service and not an AI SaaS product. It must run offline, persist notes locally, provide organization and search workflows, and display a rule-based "AI context" panel without calling external model APIs.

## Goals / Non-Goals

**Goals:**

- Build a Wails desktop application with Go backend services and a Vue 3, TypeScript, Tailwind frontend.
- Match the Figma workspace at a practical production fidelity: title bar, global rail, knowledge sidebar, note list, editor, and context inspector.
- Persist notebooks, notes, tags, extracted tasks, and note relations in local SQLite using Gorm.
- Support note CRUD, notebook and tag management, starring, archive/delete behavior, filtering, and local search.
- Generate summaries, extracted tasks, and related notes through deterministic local rules.
- Keep the app usable with no network connection and persist data across restarts.
- Provide focused backend and frontend tests around data, rules, search, state, and rendering.

**Non-Goals:**

- No cloud sync, accounts, remote storage, or conflict resolution.
- No real LLM or external AI API integration.
- No multi-user collaboration.
- No mobile or responsive web app target beyond a reasonable desktop minimum size.
- No complex block editor; the first version stores Markdown-like text and provides a light editing toolbar.
- No Gin-based primary UI API. Gin is optional local debug infrastructure only.

## Decisions

### Use Wails service bindings as the primary app boundary

Frontend code will call Go services exposed through Wails bindings: `AppService`, `NotebookService`, `NoteService`, `TagService`, `SearchService`, and `InsightService`.

Alternatives considered:

- Local Gin REST API: clearer web-style separation but adds port lifecycle, local exposure, CORS, and desktop-specific failure modes.
- Pure frontend prototype first: faster visual progress but creates data and service rework later.

Rationale: Wails bindings are simpler for a single-user desktop app, avoid unnecessary HTTP overhead, and fit the local-first constraint.

### Keep Gin optional and debug-only

Gin can be included as `DebugHttpService` for local endpoints such as `/health` and `/debug/notes`, disabled by default. It must not be required for normal UI operation.

Rationale: This preserves the requested stack without making the desktop UI depend on an unnecessary local web server.

### Use SQLite plus Gorm migrations

The app will store local data in SQLite. Gorm will define and migrate tables for notebooks, notes, tags, note-tag joins, extracted tasks, and note relations.

Rationale: SQLite is embedded, reliable offline, easy to back up, and appropriate for a single-user desktop knowledge base.

### Prefer FTS5 search with fallback

`SearchService` will attempt to use SQLite FTS5 for title and body search. If FTS5 is unavailable in the runtime build, the service will fall back to normalized `LIKE` queries.

Rationale: Search must keep working even if the SQLite build lacks FTS5 support.

### Run insight updates after note saves

After a note is saved, the backend will update summary, extracted tasks, search index, and note relations asynchronously or in a short follow-up operation. Editor save should not block on all insight work.

Rationale: Editing must feel responsive. Insight data can refresh shortly after persistence succeeds.

### Implement local rule-based insights

The insight engine will use deterministic rules:

- Summary: derive from title, first content paragraphs, and frequent keywords.
- Tasks: detect Markdown task markers, imperative phrases, and configured Chinese/English action triggers.
- Related notes: score title terms, tags, notebook proximity, body keyword overlap, and recency.

Rationale: The first version must provide real offline behavior without external AI dependencies.

### Model frontend state by workspace domain

The frontend will use four Pinia stores:

- `workspaceStore`: selected notebook, selected note, filters, panel state.
- `notesStore`: note list, current note detail, save state, search result state.
- `taxonomyStore`: notebooks, tags, counts, storage estimate.
- `insightStore`: summary, related notes, extracted tasks, refresh state.

Rationale: These boundaries map to the visible workspace and keep editor, taxonomy, and context panel updates understandable.

## Risks / Trade-offs

- Rule-based insight quality is limited compared with real AI -> Make the UI wording and spec clear that this is local rule intelligence, and keep rules deterministic and testable.
- Figma fidelity can conflict with flexible desktop sizing -> Set a minimum desktop size and implement constrained columns that scale predictably.
- Markdown editing is less powerful than a block editor -> Keep storage simple now and avoid locking future editor replacement out of the data model.
- FTS5 availability can vary -> Detect support at startup and test both FTS and fallback search paths.
- Async insight refresh can show stale context briefly -> Store refresh status and update the right panel after recalculation completes.
- The repository is not currently a Git repository -> OpenSpec artifacts can be created, but Git commit steps cannot be completed until the repo is initialized.

## Migration Plan

1. Scaffold Wails, frontend, Tailwind, and test tooling around the existing Go module.
2. Replace the starter `main.go` with Wails application startup.
3. Add Gorm models and migration initialization.
4. Seed default notebooks and sample content only when the database is empty.
5. Build backend services and Wails bindings.
6. Build the Figma-inspired frontend shell and connect service calls.
7. Add search, insight rules, and tests.

Rollback is straightforward during development: remove the generated Wails/frontend structure and restore the starter entry point. Runtime database files should remain outside source control.

## Open Questions

- The exact Markdown editor library can be selected during implementation based on dependency fit and Wails compatibility.
- The final Gin debug endpoints can be minimal unless debugging needs expand during implementation.
