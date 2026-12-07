package services

import (
	"notes/internal/search"
	"notes/internal/storage"
)

type CreateNoteRequest struct {
	NotebookID uint   `json:"notebookId"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

type UpdateNoteRequest struct {
	ID         uint   `json:"id"`
	NotebookID *uint  `json:"notebookId,omitempty"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	IsStarred  *bool  `json:"isStarred,omitempty"`
	Status     string `json:"status"`
}

type ListNotesRequest struct {
	NotebookID      uint `json:"notebookId"`
	IncludeArchived bool `json:"includeArchived"`
}

type ReorderNotesRequest struct {
	NoteIDs []uint `json:"noteIds"`
}

type NoteService struct {
	repo     *storage.Repository
	insights *InsightService
	search   *search.Service
}

func NewNoteService(repo *storage.Repository, insightService *InsightService, searchService *search.Service) *NoteService {
	return &NoteService{repo: repo, insights: insightService, search: searchService}
}

func (s *NoteService) Create(request CreateNoteRequest) (NoteDTO, error) {
	note, err := s.repo.CreateNote(storage.CreateNoteInput{
		NotebookID: request.NotebookID,
		Title:      request.Title,
		Content:    request.Content,
	})
	if err != nil {
		return NoteDTO{}, err
	}
	_ = s.search.RefreshIndex(note.ID)
	_ = s.insights.Refresh(note.ID)
	updated, err := s.repo.GetNote(note.ID)
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTO(updated), nil
}

func (s *NoteService) Get(id uint) (NoteDTO, error) {
	note, err := s.repo.GetNote(id)
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTO(note), nil
}

func (s *NoteService) Update(request UpdateNoteRequest) (NoteDTO, error) {
	note, err := s.repo.UpdateNote(storage.UpdateNoteInput{
		ID:         request.ID,
		NotebookID: request.NotebookID,
		Title:      request.Title,
		Content:    request.Content,
		IsStarred:  request.IsStarred,
		Status:     request.Status,
	})
	if err != nil {
		return NoteDTO{}, err
	}
	_ = s.search.RefreshIndex(note.ID)
	_ = s.insights.Refresh(note.ID)
	updated, err := s.repo.GetNote(note.ID)
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTO(updated), nil
}

func (s *NoteService) List(request ListNotesRequest) ([]NoteDTO, error) {
	notes, err := s.repo.ListNotes(request.NotebookID, request.IncludeArchived)
	if err != nil {
		return nil, err
	}
	return toNoteDTOs(notes), nil
}

func (s *NoteService) Reorder(request ReorderNotesRequest) error {
	return s.repo.ReorderNotes(request.NoteIDs)
}

func (s *NoteService) ListTrash() ([]NoteDTO, error) {
	notes, err := s.repo.ListTrashedNotes()
	if err != nil {
		return nil, err
	}
	return toNoteDTOs(notes), nil
}

func (s *NoteService) Archive(id uint) error {
	return s.repo.ArchiveNote(id)
}

func (s *NoteService) Restore(id uint) error {
	return s.repo.RestoreNote(id)
}

func (s *NoteService) Star(id uint, starred bool) error {
	return s.repo.StarNote(id, starred)
}

func (s *NoteService) Delete(id uint) error {
	return s.repo.DeleteNote(id)
}

func (s *NoteService) EmptyTrash() error {
	return s.repo.EmptyTrash()
}
