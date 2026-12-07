package services

import "notes/internal/search"

type SearchRequest struct {
	Text            string `json:"text"`
	NotebookID      uint   `json:"notebookId"`
	IncludeArchived bool   `json:"includeArchived"`
	TagID           uint   `json:"tagId"`
	Status          string `json:"status"`
}

type SearchService struct {
	search *search.Service
}

func NewSearchService(searchService *search.Service) *SearchService {
	return &SearchService{search: searchService}
}

func (s *SearchService) Query(request SearchRequest) ([]SearchResultDTO, error) {
	results, err := s.search.Query(search.Query{
		Text:            request.Text,
		NotebookID:      request.NotebookID,
		IncludeArchived: request.IncludeArchived,
		TagID:           request.TagID,
		Status:          request.Status,
	})
	if err != nil {
		return nil, err
	}
	return toSearchResultDTOs(results), nil
}

func (s *SearchService) Capability() search.Capability {
	return s.search.Capability()
}
