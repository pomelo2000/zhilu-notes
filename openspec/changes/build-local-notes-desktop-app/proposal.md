## Why

The repository currently contains only a minimal Go starter, while the product goal is a usable desktop notes application matching the provided Figma workspace design. This change defines and builds the first complete local-first version so the app can be used offline for note capture, organization, search, and rule-based knowledge context.

## What Changes

- Create a Wails desktop application using Go for the backend and Vue 3, TypeScript, and Tailwind for the frontend.
- Implement a local SQLite persistence layer with Gorm migrations for notebooks, notes, tags, extracted tasks, and note relations.
- Implement note CRUD, notebook and tag management, archive/delete behavior, starring, filtering, and local search.
- Implement a rule-based local insight engine for summaries, extracted tasks, and related notes without calling external AI services.
- Implement the Figma-inspired desktop workspace: title bar, global rail, knowledge sidebar, note list, editor workspace, and AI context panel.
- Use Wails service bindings as the primary frontend/backend communication path.
- Keep Gin only as an optional local debug service, not as the normal UI API path.
- Ensure the app works offline and persists data across restarts.

## Capabilities

### New Capabilities

- `desktop-shell`: Wails desktop app startup, lifecycle, local configuration, and application status.
- `notes-persistence`: Local SQLite/Gorm data model, migrations, and note/notebook/tag persistence.
- `notes-workspace-ui`: Vue/Tailwind desktop workspace matching the Figma design and supporting primary note workflows.
- `local-search`: Global and notebook-scoped local search with FTS5 where available and a fallback strategy.
- `local-insights`: Rule-based summaries, task extraction, related notes, and AI context panel data.

### Modified Capabilities

None.

## Impact

- Replaces the current Go starter entry point with a Wails application structure.
- Adds frontend dependencies for Vue 3, TypeScript, Tailwind, and supporting test tooling.
- Adds Go dependencies for Wails, Gorm, SQLite, and optional Gin debug endpoints.
- Adds local database files at runtime; generated runtime data should be excluded from source control.
- Adds service, repository, rule engine, and frontend state-management modules.
