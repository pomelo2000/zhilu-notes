package services

import "notes/internal/storage"

type CreateChecklistRequest struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type UpdateChecklistRequest struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type CreateChecklistTaskRequest struct {
	ChecklistID uint   `json:"checklistId"`
	Title       string `json:"title"`
	SortOrder   int    `json:"sortOrder"`
}

type UpdateChecklistTaskRequest struct {
	ID          uint   `json:"id"`
	ChecklistID uint   `json:"checklistId"`
	Title       string `json:"title"`
	IsDone      bool   `json:"isDone"`
	SortOrder   int    `json:"sortOrder"`
}

type ChecklistService struct {
	repo *storage.Repository
}

func NewChecklistService(repo *storage.Repository) *ChecklistService {
	return &ChecklistService{repo: repo}
}

func (s *ChecklistService) List() ([]ChecklistDTO, error) {
	checklists, err := s.repo.ListChecklists()
	if err != nil {
		return nil, err
	}
	return toChecklistDTOs(checklists), nil
}

func (s *ChecklistService) Create(request CreateChecklistRequest) (ChecklistDTO, error) {
	checklist, err := s.repo.CreateChecklist(storage.CreateChecklistInput{
		Name:      request.Name,
		SortOrder: request.SortOrder,
	})
	if err != nil {
		return ChecklistDTO{}, err
	}
	return toChecklistDTO(checklist), nil
}

func (s *ChecklistService) Update(request UpdateChecklistRequest) (ChecklistDTO, error) {
	checklist, err := s.repo.UpdateChecklist(storage.UpdateChecklistInput{
		ID:        request.ID,
		Name:      request.Name,
		SortOrder: request.SortOrder,
	})
	if err != nil {
		return ChecklistDTO{}, err
	}
	return toChecklistDTO(checklist), nil
}

func (s *ChecklistService) Delete(id uint) error {
	return s.repo.DeleteChecklist(id)
}

func (s *ChecklistService) ListTasks(checklistID uint) ([]ChecklistTaskDTO, error) {
	tasks, err := s.repo.ListChecklistTasks(checklistID)
	if err != nil {
		return nil, err
	}
	return toChecklistTaskDTOs(tasks), nil
}

func (s *ChecklistService) CreateTask(request CreateChecklistTaskRequest) (ChecklistTaskDTO, error) {
	task, err := s.repo.CreateChecklistTask(storage.CreateChecklistTaskInput{
		ChecklistID: request.ChecklistID,
		Title:       request.Title,
		SortOrder:   request.SortOrder,
	})
	if err != nil {
		return ChecklistTaskDTO{}, err
	}
	return toChecklistTaskDTO(task), nil
}

func (s *ChecklistService) UpdateTask(request UpdateChecklistTaskRequest) (ChecklistTaskDTO, error) {
	task, err := s.repo.UpdateChecklistTask(storage.UpdateChecklistTaskInput{
		ID:          request.ID,
		ChecklistID: request.ChecklistID,
		Title:       request.Title,
		IsDone:      request.IsDone,
		SortOrder:   request.SortOrder,
	})
	if err != nil {
		return ChecklistTaskDTO{}, err
	}
	return toChecklistTaskDTO(task), nil
}

func (s *ChecklistService) DeleteTask(id uint) error {
	return s.repo.DeleteChecklistTask(id)
}
