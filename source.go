package zoneloader

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
)

type Source interface {
	Open(context.Context, string) (io.ReadCloser, error)
}
type MemorySource struct {
	mu    sync.RWMutex
	files map[string]string
}

func NewMemorySource(files map[string]string) *MemorySource {
	copyFiles := make(map[string]string, len(files))
	for key, value := range files {
		copyFiles[key] = value
	}
	return &MemorySource{files: copyFiles}
}
func (s *MemorySource) Open(_ context.Context, name string) (io.ReadCloser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrZoneNotFound, name)
	}
	return io.NopCloser(strings.NewReader(value)), nil
}
