## ADDED Requirements

### Requirement: Workspace layout

The system SHALL render a desktop notes workspace matching the structure of the provided Figma design.

#### Scenario: Main workspace loads

- **WHEN** the application opens successfully
- **THEN** the frontend MUST display a title bar, global rail, knowledge sidebar, note list panel, editor workspace, and AI context panel

### Requirement: Title bar status

The system SHALL display application identity, global search entry, and local save status in the title bar.

#### Scenario: Note save completes

- **WHEN** the current note is saved successfully
- **THEN** the title bar or editor status MUST show a local saved timestamp

### Requirement: Knowledge sidebar

The system SHALL display system views, notebooks, tags, and storage usage in the knowledge sidebar.

#### Scenario: User selects a notebook

- **WHEN** the user selects a notebook in the sidebar
- **THEN** the note list MUST update to show active notes belonging to that notebook

#### Scenario: User creates a new note from sidebar

- **WHEN** the user activates the new note action
- **THEN** the system MUST create a note in the selected notebook and select it for editing

### Requirement: Note list panel

The system SHALL display notes with title, excerpt, tags, update time, and selected state.

#### Scenario: User selects a note

- **WHEN** the user clicks a note row
- **THEN** the editor MUST load that note and the context panel MUST load insight data for that note

#### Scenario: User filters note list

- **WHEN** the user applies a list filter such as all, needs organization, or referenced
- **THEN** the note list MUST show only matching notes

### Requirement: Editor workspace

The system SHALL provide a lightweight Markdown-oriented editor for title and body editing.

#### Scenario: User edits body content

- **WHEN** the user changes the note body
- **THEN** the frontend MUST debounce save requests and show pending, saved, or error state

#### Scenario: User uses formatting controls

- **WHEN** the user activates toolbar controls for bold, italic, heading, or task item
- **THEN** the editor MUST apply the corresponding Markdown-oriented formatting to the current selection or insertion point

### Requirement: Keyboard shortcuts

The system SHALL support primary desktop shortcuts for note creation and global search.

#### Scenario: User presses new note shortcut

- **WHEN** the user presses Ctrl+N or Cmd+N
- **THEN** the system MUST create and select a new note

#### Scenario: User presses command search shortcut

- **WHEN** the user presses Ctrl+K or Cmd+K
- **THEN** the system MUST focus the global search input

### Requirement: Context panel rendering

The system SHALL render local insight data in the right-side context panel.

#### Scenario: Insight data is available

- **WHEN** the selected note has summary, related notes, extracted tasks, and relation data
- **THEN** the context panel MUST display those sections without requiring network access
