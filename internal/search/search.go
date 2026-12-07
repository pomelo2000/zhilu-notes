package search

import (
	"sort"
	"strings"
	"unicode"

	"notes/internal/domain"
	"notes/internal/plain"
	"notes/internal/storage"
)

type Query struct {
	Text            string
	NotebookID      uint
	IncludeArchived bool
	TagID           uint
	Status          string
}

type Capability struct {
	Available bool   `json:"available"`
	Mode      string `json:"mode"`
}

type Result struct {
	ID         uint         `json:"id"`
	NotebookID uint         `json:"notebookId"`
	Title      string       `json:"title"`
	Content    string       `json:"content"`
	Excerpt    string       `json:"excerpt"`
	Tags       []domain.Tag `json:"tags"`
	UpdatedAt  string       `json:"updatedAt"`
	Score      int          `json:"score"`
}

type Service struct {
	repo       *storage.Repository
	ftsChecked bool
	ftsReady   bool
}

func NewService(repo *storage.Repository) *Service {
	service := &Service{repo: repo}
	service.ensureFTS()
	return service
}

func (s *Service) Capability() Capability {
	if s.ensureFTS() {
		return Capability{Available: true, Mode: "fts5"}
	}
	return Capability{Available: true, Mode: "fallback"}
}

func (s *Service) Query(query Query) ([]Result, error) {
	text := strings.TrimSpace(query.Text)
	if text == "" {
		notes, err := s.repo.ListNotes(query.NotebookID, query.IncludeArchived)
		if err != nil {
			return nil, err
		}
		return toResults(notes, nil), nil
	}

	terms := normalizeTerms(text)
	if s.ensureFTS() && query.TagID == 0 && query.Status == "" {
		results, err := s.queryFTS(query, terms)
		if err == nil && len(results) > 0 {
			return results, nil
		}
	}

	notes, err := s.repo.ListNotes(query.NotebookID, query.IncludeArchived)
	if err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(notes))
	for _, note := range notes {
		if query.Status != "" && note.Status != query.Status {
			continue
		}
		if query.TagID != 0 && !hasTag(note, query.TagID) {
			continue
		}

		score := scoreNote(note, terms)
		if score == 0 {
			continue
		}
		result := toResult(note, score)
		results = append(results, result)
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].ID > results[j].ID
		}
		return results[i].Score > results[j].Score
	})

	return results, nil
}

func (s *Service) RefreshIndex(noteID uint) error {
	if !s.ensureFTS() {
		return nil
	}
	note, err := s.repo.GetNote(noteID)
	if err != nil {
		return err
	}
	db := s.repo.DB()
	if err := db.Exec("DELETE FROM notes_fts WHERE rowid = ?", note.ID).Error; err != nil {
		return err
	}
	return db.Exec("INSERT INTO notes_fts(rowid, title, content) VALUES (?, ?, ?)", note.ID, note.Title, note.Content).Error
}

func (s *Service) ensureFTS() bool {
	if s.ftsChecked {
		return s.ftsReady
	}
	s.ftsChecked = true
	db := s.repo.DB()
	if db == nil {
		return false
	}

	sqlDB, err := db.DB()
	if err != nil {
		return false
	}

	_, err = sqlDB.Exec("CREATE VIRTUAL TABLE IF NOT EXISTS notes_search_probe USING fts5(content)")
	if err != nil {
		return false
	}
	_, _ = sqlDB.Exec("DROP TABLE IF EXISTS notes_search_probe")
	if err := db.Exec("CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(title, content)").Error; err != nil {
		return false
	}
	s.ftsReady = true
	return true
}

func (s *Service) queryFTS(query Query, terms []string) ([]Result, error) {
	match := strings.Join(terms, " ")
	if strings.TrimSpace(match) == "" {
		return nil, nil
	}

	var rows []struct {
		ID uint
	}
	db := s.repo.DB().Raw("SELECT rowid as id FROM notes_fts WHERE notes_fts MATCH ? ORDER BY rank", match)
	if err := db.Scan(&rows).Error; err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(rows))
	for _, row := range rows {
		note, err := s.repo.GetNote(row.ID)
		if err != nil || note.IsArchived && !query.IncludeArchived {
			continue
		}
		if query.NotebookID != 0 && note.NotebookID != query.NotebookID {
			continue
		}
		results = append(results, toResult(note, scoreNote(note, terms)))
	}
	return results, nil
}

func toResults(notes []domain.Note, scores map[uint]int) []Result {
	results := make([]Result, 0, len(notes))
	for _, note := range notes {
		score := 0
		if scores != nil {
			score = scores[note.ID]
		}
		results = append(results, toResult(note, score))
	}
	return results
}

func toResult(note domain.Note, score int) Result {
	return Result{
		ID:         note.ID,
		NotebookID: note.NotebookID,
		Title:      note.Title,
		Content:    note.Content,
		Excerpt:    excerpt(note.Content),
		Tags:       note.Tags,
		UpdatedAt:  note.UpdatedAt.Format("2006-01-02 15:04:05"),
		Score:      score,
	}
}

func scoreNote(note domain.Note, terms []string) int {
	title := strings.ToLower(note.Title)
	content := strings.ToLower(plain.Inline(note.Content))
	score := 0

	for _, term := range terms {
		if term == "" {
			continue
		}
		if strings.Contains(title, term) {
			score += 100
		}
		if strings.Contains(content, term) {
			score += 30
		}
		for _, tag := range note.Tags {
			if strings.Contains(strings.ToLower(tag.Name), term) {
				score += 50
			}
		}
	}

	return score
}

func normalizeTerms(text string) []string {
	lowered := strings.ToLower(text)
	fields := strings.FieldsFunc(lowered, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	seen := map[string]bool{}
	terms := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" || seen[field] {
			continue
		}
		seen[field] = true
		terms = append(terms, field)
	}
	return terms
}

func hasTag(note domain.Note, tagID uint) bool {
	for _, tag := range note.Tags {
		if tag.ID == tagID {
			return true
		}
	}
	return false
}

func excerpt(content string) string {
	content = strings.TrimSpace(strings.ReplaceAll(plain.Inline(content), "\n", " "))
	if len([]rune(content)) <= 72 {
		return content
	}
	runes := []rune(content)
	return string(runes[:72]) + "..."
}
