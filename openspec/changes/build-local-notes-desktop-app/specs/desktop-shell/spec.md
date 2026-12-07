## ADDED Requirements

### Requirement: Desktop app startup

The system SHALL start as a Wails desktop application and initialize backend services before rendering the main workspace.

#### Scenario: First launch creates local runtime state

- **WHEN** the user launches the application for the first time
- **THEN** the system MUST create the local app data directory, initialize the SQLite database, run migrations, and render the main window

#### Scenario: Relaunch uses existing state

- **WHEN** the user relaunches the application after previous use
- **THEN** the system MUST reuse the existing local database and restore persisted notebooks, notes, tags, tasks, and relations

### Requirement: Desktop window constraints

The system SHALL provide a desktop workspace window optimized for the Figma layout.

#### Scenario: Window opens at supported dimensions

- **WHEN** the main window is created
- **THEN** the system MUST use dimensions that can display the title bar, rail, sidebar, note list, editor, and context panel without overlap

#### Scenario: User resizes below minimum

- **WHEN** the user attempts to resize the window below the supported desktop minimum
- **THEN** the system MUST preserve a minimum usable layout size

### Requirement: Wails service bindings

The system SHALL expose application behavior to the frontend through Wails service bindings.

#### Scenario: Frontend requests app status

- **WHEN** the frontend requests application status through the Wails binding
- **THEN** the backend MUST return startup, database, save status, and search capability information without requiring an HTTP server

### Requirement: Configurable debug HTTP service

The system SHALL keep any Gin-based debug service configurable and disabled by default, and normal UI behavior SHALL NOT depend on it.

#### Scenario: Debug server disabled

- **WHEN** the Gin debug service is disabled
- **THEN** all normal workspace actions MUST still work through Wails bindings

#### Scenario: Debug server enabled

- **WHEN** the Gin debug service is enabled for local development
- **THEN** it MUST bind only to a local interface and expose debug or health endpoints only
