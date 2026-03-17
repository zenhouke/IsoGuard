package resource

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRegistryCleanupReverseOrder(t *testing.T) {
	r := NewRegistry()
	var calls []string

	_ = r.Register("a", "1", func(context.Context) error {
		calls = append(calls, "a1")
		return nil
	})
	_ = r.Register("b", "2", func(context.Context) error {
		calls = append(calls, "b2")
		return nil
	})

	if err := r.Cleanup(context.Background()); err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}

	expected := []string{"b2", "a1"}
	if !reflect.DeepEqual(expected, calls) {
		t.Fatalf("cleanup order mismatch: expected %v, got %v", expected, calls)
	}
}

func TestRegistryRegisterDeduplicate(t *testing.T) {
	r := NewRegistry()
	count := 0
	cleanup := func(context.Context) error {
		count++
		return nil
	}
	if err := r.Register("kind", "id", cleanup); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if err := r.Register("kind", "id", cleanup); err != nil {
		t.Fatalf("dedup register should not fail: %v", err)
	}
	if err := r.Cleanup(context.Background()); err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected cleanup count 1, got %d", count)
	}
}

func TestRegistryCleanupErrorAggregation(t *testing.T) {
	r := NewRegistry()
	errOne := errors.New("one")
	errTwo := errors.New("two")
	_ = r.Register("k", "1", func(context.Context) error { return errOne })
	_ = r.Register("k", "2", func(context.Context) error { return errTwo })

	err := r.Cleanup(context.Background())
	if err == nil {
		t.Fatalf("expected aggregated cleanup error")
	}
	if !errors.Is(err, errOne) || !errors.Is(err, errTwo) {
		t.Fatalf("expected aggregated error to include both causes, got %v", err)
	}
}
