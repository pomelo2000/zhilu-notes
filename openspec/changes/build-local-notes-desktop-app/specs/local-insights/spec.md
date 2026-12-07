## ADDED Requirements

### Requirement: Rule-based summary

The system SHALL generate a local summary for a note without calling external AI services.

#### Scenario: Note has enough content

- **WHEN** a note is saved with title and body content
- **THEN** the insight engine MUST generate a concise summary from the title, leading paragraphs, and frequent terms

#### Scenario: Note has minimal content

- **WHEN** a note has too little content for a meaningful summary
- **THEN** the insight engine MUST return an empty or minimal summary without failing the save operation

### Requirement: Task extraction

The system SHALL extract actionable tasks from note content using deterministic local rules.

#### Scenario: Markdown task markers exist

- **WHEN** note content contains Markdown task markers
- **THEN** the system MUST persist extracted tasks linked to the source note

#### Scenario: Action trigger phrases exist

- **WHEN** note content contains configured action trigger phrases
- **THEN** the system MUST extract candidate tasks with source text and confidence score

### Requirement: Related notes

The system SHALL calculate related notes for the selected note using local scoring.

#### Scenario: Related notes are calculated

- **WHEN** a note is saved or selected
- **THEN** the system MUST score candidate notes by title terms, tag overlap, body keywords, notebook proximity, and recency

#### Scenario: Related note results are returned

- **WHEN** the context panel requests related notes
- **THEN** the system MUST return ranked notes with score and reason fields

### Requirement: Insight refresh lifecycle

The system SHALL refresh insight data after note changes without blocking editor persistence.

#### Scenario: Note save completes

- **WHEN** a note save succeeds
- **THEN** the system MUST trigger insight recalculation for that note and allow the editor to continue accepting input

#### Scenario: Insight refresh fails

- **WHEN** insight recalculation fails
- **THEN** the system MUST preserve the saved note and expose an insight error state without corrupting existing note data

### Requirement: Action plan generation

The system SHALL implement the context panel action button through local rules.

#### Scenario: User generates action plan

- **WHEN** the user activates the generate action plan control
- **THEN** the system MUST refresh extracted tasks and return the updated task list without calling an external model API
