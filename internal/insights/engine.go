package insights

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"notes/internal/domain"
	"notes/internal/plain"
)

type Engine struct {
	triggers []string
}

func NewEngine() *Engine {
	return &Engine{
		triggers: []string{"需要", "补充", "整理", "评估", "跟进", "完成", "todo", "action"},
	}
}

func (e *Engine) Summarize(note domain.Note) string {
	content := normalizeSpaces(plain.FromHTML(note.Content))
	if content == "" {
		return strings.TrimSpace(note.Title)
	}

	paragraphs := splitParagraphs(content)
	if len(paragraphs) == 0 {
		return strings.TrimSpace(note.Title)
	}

	summary := paragraphs[0]
	if len([]rune(summary)) > 96 {
		runes := []rune(summary)
		summary = string(runes[:96])
	}
	return strings.TrimSpace(summary)
}

func (e *Engine) ExtractTasks(note domain.Note) []domain.ExtractedTask {
	lines := strings.Split(plain.FromHTML(note.Content), "\n")
	tasks := make([]domain.ExtractedTask, 0)
	seen := map[string]bool{}
	markdownTask := regexp.MustCompile(`^\s*[-*]\s+\[[ xX]\]\s+(.+?)\s*$`)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if matches := markdownTask.FindStringSubmatch(trimmed); len(matches) == 2 {
			title := strings.TrimSpace(matches[1])
			if title != "" && !seen[title] {
				seen[title] = true
				tasks = append(tasks, domain.ExtractedTask{
					NoteID:     note.ID,
					Title:      title,
					SourceText: trimmed,
					IsDone:     strings.Contains(strings.ToLower(trimmed), "[x]"),
					Confidence: 0.95,
				})
			}
			continue
		}

		lowered := strings.ToLower(trimmed)
		for _, trigger := range e.triggers {
			if strings.Contains(lowered, strings.ToLower(trigger)) {
				title := trimSentence(trimmed)
				if title != "" && !seen[title] {
					seen[title] = true
					tasks = append(tasks, domain.ExtractedTask{
						NoteID:     note.ID,
						Title:      title,
						SourceText: trimmed,
						Confidence: 0.72,
					})
				}
				break
			}
		}
	}

	return tasks
}

func (e *Engine) RelatedNotes(source domain.Note, candidates []domain.Note, limit int) []domain.NoteRelation {
	sourceTerms := termSet(source.Title + " " + plain.Inline(source.Content))
	sourceTags := tagSet(source.Tags)

	relations := make([]domain.NoteRelation, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.ID == source.ID {
			continue
		}

		score := 0.0
		reasons := make([]string, 0, 4)

		candidateTerms := termSet(candidate.Title + " " + plain.Inline(candidate.Content))
		overlap := overlapCount(sourceTerms, candidateTerms)
		if overlap > 0 {
			score += float64(overlap) * 0.18
			reasons = append(reasons, "关键词重叠")
		}

		tagOverlap := overlapCount(sourceTags, tagSet(candidate.Tags))
		if tagOverlap > 0 {
			score += float64(tagOverlap) * 0.32
			reasons = append(reasons, "标签相同")
		}

		if source.NotebookID != 0 && source.NotebookID == candidate.NotebookID {
			score += 0.2
			reasons = append(reasons, "同一笔记本")
		}

		if score <= 0.25 {
			continue
		}
		if score > 1 {
			score = 1
		}

		relations = append(relations, domain.NoteRelation{
			SourceNoteID: source.ID,
			TargetNoteID: candidate.ID,
			Score:        score,
			Reason:       strings.Join(reasons, "、"),
		})
	}

	sort.SliceStable(relations, func(i, j int) bool {
		if relations[i].Score == relations[j].Score {
			return relations[i].TargetNoteID > relations[j].TargetNoteID
		}
		return relations[i].Score > relations[j].Score
	})

	if limit > 0 && len(relations) > limit {
		return relations[:limit]
	}
	return relations
}

func normalizeSpaces(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func splitParagraphs(text string) []string {
	raw := strings.Split(text, "\n")
	paragraphs := make([]string, 0, len(raw))
	for _, paragraph := range raw {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph != "" {
			paragraphs = append(paragraphs, paragraph)
		}
	}
	return paragraphs
}

func trimSentence(text string) string {
	text = strings.TrimSpace(text)
	text = strings.Trim(text, "。.!！?？")
	if len([]rune(text)) > 80 {
		runes := []rune(text)
		text = string(runes[:80])
	}
	return text
}

func termSet(text string) map[string]bool {
	terms := map[string]bool{}
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		terms[field] = true
	}
	return terms
}

func tagSet(tags []domain.Tag) map[string]bool {
	set := map[string]bool{}
	for _, tag := range tags {
		if tag.ID != 0 {
			set["tag:"+stringID(tag.ID)] = true
		}
		if strings.TrimSpace(tag.Name) != "" {
			set["name:"+strings.ToLower(tag.Name)] = true
		}
	}
	return set
}

func stringID(id uint) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace((&idStringer{id: id}).String()), " "), " "))
}

type idStringer struct {
	id uint
}

func (s *idStringer) String() string {
	digits := []byte{}
	id := s.id
	if id == 0 {
		return "0"
	}
	for id > 0 {
		digits = append([]byte{byte('0' + id%10)}, digits...)
		id /= 10
	}
	return string(digits)
}

func overlapCount(left, right map[string]bool) int {
	count := 0
	for term := range left {
		if right[term] {
			count++
		}
	}
	return count
}
