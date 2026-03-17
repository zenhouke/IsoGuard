package resource

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type CleanupFunc func(ctx context.Context) error

type Record struct {
	Kind    string
	ID      string
	Cleanup CleanupFunc
}

type Registry struct {
	mu      sync.Mutex
	order   []string
	records map[string]Record
}

func NewRegistry() *Registry {
	return &Registry{records: make(map[string]Record)}
}

func (r *Registry) Register(kind, id string, cleanup CleanupFunc) error {
	if kind == "" || id == "" {
		return fmt.Errorf("resource kind and id are required")
	}
	if cleanup == nil {
		return fmt.Errorf("cleanup function is required")
	}

	key := kind + ":" + id

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.records[key]; exists {
		return nil
	}
	r.records[key] = Record{Kind: kind, ID: id, Cleanup: cleanup}
	r.order = append(r.order, key)
	return nil
}

func (r *Registry) Cleanup(ctx context.Context) error {
	r.mu.Lock()
	keys := make([]string, len(r.order))
	copy(keys, r.order)
	records := make(map[string]Record, len(r.records))
	for k, v := range r.records {
		records[k] = v
	}
	r.order = nil
	r.records = make(map[string]Record)
	r.mu.Unlock()

	var cleanupErr error
	for i := len(keys) - 1; i >= 0; i-- {
		if ctx != nil && ctx.Err() != nil {
			cleanupErr = errors.Join(cleanupErr, ctx.Err())
			break
		}
		rec, exists := records[keys[i]]
		if !exists {
			continue
		}
		if err := rec.Cleanup(ctx); err != nil {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("cleanup %s/%s failed: %w", rec.Kind, rec.ID, err))
		}
	}
	return cleanupErr
}
