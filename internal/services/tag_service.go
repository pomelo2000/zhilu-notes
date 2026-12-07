package services

import "notes/internal/storage"

type CreateTagRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type UpdateTagRequest struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type TagService struct {
	repo *storage.Repository
}

func NewTagService(repo *storage.Repository) *TagService {
	return &TagService{repo: repo}
}

func (s *TagService) Create(request CreateTagRequest) (TagDTO, error) {
	tag, err := s.repo.CreateTag(storage.CreateTagInput{Name: request.Name, Color: request.Color})
	if err != nil {
		return TagDTO{}, err
	}
	return toTagDTO(tag), nil
}

func (s *TagService) List() ([]TagDTO, error) {
	tags, err := s.repo.ListTags()
	if err != nil {
		return nil, err
	}
	return toTagDTOs(tags), nil
}

func (s *TagService) Update(request UpdateTagRequest) (TagDTO, error) {
	tag, err := s.repo.UpdateTag(storage.UpdateTagInput{ID: request.ID, Name: request.Name, Color: request.Color})
	if err != nil {
		return TagDTO{}, err
	}
	return toTagDTO(tag), nil
}

func (s *TagService) Delete(id uint) error {
	return s.repo.DeleteTag(id)
}

func (s *TagService) Assign(noteID, tagID uint) error {
	return s.repo.AssignTag(noteID, tagID)
}

func (s *TagService) Remove(noteID, tagID uint) error {
	return s.repo.RemoveTag(noteID, tagID)
}
