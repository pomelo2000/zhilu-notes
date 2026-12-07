package services

import (
	"notes/internal/insights"
	"notes/internal/storage"
)

type InsightService struct {
	repo   *storage.Repository
	engine *insights.Engine
}

func NewInsightService(repo *storage.Repository, engine *insights.Engine) *InsightService {
	return &InsightService{repo: repo, engine: engine}
}

func (s *InsightService) Refresh(noteID uint) error {
	note, err := s.repo.GetNote(noteID)
	if err != nil {
		return err
	}

	summary := s.engine.Summarize(note)
	tasks := s.engine.ExtractTasks(note)
	notes, err := s.repo.ListNotes(0, false)
	if err != nil {
		return err
	}
	relations := s.engine.RelatedNotes(note, notes, 5)
	return s.repo.ReplaceInsights(noteID, summary, tasks, relations)
}

func (s *InsightService) Context(noteID uint) (InsightContextDTO, error) {
	note, err := s.repo.GetNote(noteID)
	if err != nil {
		return InsightContextDTO{}, err
	}
	if note.Summary == "" {
		if err := s.Refresh(noteID); err != nil {
			return InsightContextDTO{Status: "error", Error: err.Error()}, nil
		}
		note, err = s.repo.GetNote(noteID)
		if err != nil {
			return InsightContextDTO{}, err
		}
	}

	tasks, err := s.repo.ListTasks(noteID)
	if err != nil {
		return InsightContextDTO{}, err
	}
	relations, err := s.repo.ListRelations(noteID)
	if err != nil {
		return InsightContextDTO{}, err
	}

	related := make([]RelatedNoteDTO, 0, len(relations))
	for _, relation := range relations {
		target, err := s.repo.GetNote(relation.TargetNoteID)
		if err != nil {
			continue
		}
		related = append(related, RelatedNoteDTO{Note: toNoteDTO(target), Relation: toRelationDTO(relation)})
	}

	return InsightContextDTO{
		Summary:      note.Summary,
		Tasks:        toTaskDTOs(tasks),
		RelatedNotes: related,
		Status:       "ready",
	}, nil
}

func (s *InsightService) GenerateActionPlan(noteID uint) (InsightContextDTO, error) {
	if err := s.Refresh(noteID); err != nil {
		return InsightContextDTO{}, err
	}
	return s.Context(noteID)
}
