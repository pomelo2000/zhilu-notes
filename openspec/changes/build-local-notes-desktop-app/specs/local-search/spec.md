## ADDED Requirements

### Requirement: Search capability detection

The system SHALL detect whether SQLite FTS5 search is available at startup.

#### Scenario: FTS5 is available

- **WHEN** the application initializes search
- **THEN** the system MUST use an FTS-backed index for title and body search

#### Scenario: FTS5 is unavailable

- **WHEN** the application initializes search and FTS5 is unavailable
- **THEN** the system MUST use a normalized fallback search path based on SQLite queries

### Requirement: Global note search

The system SHALL allow users to search notes across all active notebooks.

#### Scenario: User enters global query

- **WHEN** the user enters a non-empty global search query
- **THEN** the system MUST return matching active notes ranked by title match, content match, tag match, and recency

### Requirement: Notebook-scoped search

The system SHALL allow users to search within the selected notebook.

#### Scenario: User searches in selected notebook

- **WHEN** the user enters a notebook-scoped search query
- **THEN** the system MUST return only matching active notes in the selected notebook

### Requirement: Search index maintenance

The system SHALL keep search results aligned with persisted note changes.

#### Scenario: Note content is updated

- **WHEN** a note title or body is saved
- **THEN** subsequent searches MUST include the updated text and exclude stale indexed text

#### Scenario: Note is archived

- **WHEN** a note is archived
- **THEN** normal active-note searches MUST exclude that note unless an archive-specific filter is used

### Requirement: Empty and invalid query handling

The system SHALL handle empty and whitespace-only search input predictably.

#### Scenario: Query is empty

- **WHEN** the search query is empty or whitespace-only
- **THEN** the system MUST return the default note list for the current workspace context instead of running a search
