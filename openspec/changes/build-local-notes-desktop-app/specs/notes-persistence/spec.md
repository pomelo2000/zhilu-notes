## ADDED Requirements

### Requirement: Local database schema

The system SHALL persist note workspace data in local SQLite using Gorm-managed schema definitions.

#### Scenario: Migration runs successfully

- **WHEN** the database is initialized
- **THEN** the system MUST create or update schema for notebooks, notes, tags, note-tag joins, extracted tasks, and note relations

### Requirement: Notebook persistence

The system SHALL allow users to create, rename, delete, list, and reorder notebooks.

#### Scenario: User creates a notebook

- **WHEN** the user creates a notebook with a valid name and color
- **THEN** the system MUST persist the notebook and include it in subsequent notebook lists

#### Scenario: User deletes a notebook with notes

- **WHEN** the user deletes a notebook that contains notes
- **THEN** the system MUST either move those notes to a default notebook or require an explicit safe handling path before deleting the notebook

### Requirement: Note persistence

The system SHALL allow users to create, read, update, archive, star, and delete notes.

#### Scenario: User creates a note

- **WHEN** the user creates a new note from the workspace
- **THEN** the system MUST persist a note with title, content, notebook, timestamps, status, and word count

#### Scenario: User edits a note

- **WHEN** the user changes note title or content
- **THEN** the system MUST persist the updated data and update the note timestamp and word count

#### Scenario: User archives a note

- **WHEN** the user archives a note
- **THEN** the system MUST remove it from normal active lists while preserving it in the database

### Requirement: Tag persistence

The system SHALL allow users to create tags and attach or remove tags from notes.

#### Scenario: User tags a note

- **WHEN** the user attaches a tag to a note
- **THEN** the system MUST persist the relationship and show the tag on the note row and note detail

#### Scenario: User removes a tag from a note

- **WHEN** the user removes a tag from a note
- **THEN** the system MUST delete only that note-tag relationship and preserve both the note and the tag

### Requirement: Persisted counts

The system SHALL provide accurate counts for notebooks, system views, and tags.

#### Scenario: Note changes notebook

- **WHEN** a note is created, archived, deleted, restored, or moved between notebooks
- **THEN** the system MUST update or recompute visible notebook and filter counts
