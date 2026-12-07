package services

import (
	"errors"

	"notes/internal/storage"
)

type DebugHTTPService struct {
	repo    *storage.Repository
	enabled bool
}

func NewDebugHTTPService(repo *storage.Repository, enabled bool) *DebugHTTPService {
	return &DebugHTTPService{repo: repo, enabled: enabled}
}

func (s *DebugHTTPService) Enabled() bool {
	return s.enabled
}

func (s *DebugHTTPService) Start() error {
	if !s.enabled {
		return errors.New("debug HTTP service is disabled")
	}
	// The first version keeps Gin debug transport opt-in. The concrete server is
	// started only when a future configuration path enables it.
	return nil
}
