package services

import "notes/internal/storage"

type CreateNotebookRequest struct {
	Name      string `json:"name"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
}

type UpdateNotebookRequest struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
}

type NotebookService struct {
	repo *storage.Repository
}

func NewNotebookService(repo *storage.Repository) *NotebookService {
	return &NotebookService{repo: repo}
}

func (s *NotebookService) Create(request CreateNotebookRequest) (NotebookDTO, error) {
	notebook, err := s.repo.CreateNotebook(storage.CreateNotebookInput{
		Name:      request.Name,
		Color:     request.Color,
		SortOrder: request.SortOrder,
	})
	if err != nil {
		return NotebookDTO{}, err
	}
	return toNotebookDTO(notebook), nil
}

func (s *NotebookService) List() ([]NotebookDTO, error) {
	notebooks, err := s.repo.ListNotebooks()
	if err != nil {
		return nil, err
	}
	return toNotebookDTOs(notebooks), nil
}

func (s *NotebookService) Update(request UpdateNotebookRequest) (NotebookDTO, error) {
	notebook, err := s.repo.UpdateNotebook(storage.UpdateNotebookInput{
		ID:        request.ID,
		Name:      request.Name,
		Color:     request.Color,
		SortOrder: request.SortOrder,
	})
	if err != nil {
		return NotebookDTO{}, err
	}
	return toNotebookDTO(notebook), nil
}

func (s *NotebookService) Delete(id uint) error {
	return s.repo.DeleteNotebook(id)
}
