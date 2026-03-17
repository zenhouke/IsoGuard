//go:build linux

package netns

import (
	"errors"
	"strings"
	"testing"
)

func TestExecuteEmptyNamespace(t *testing.T) {
	called := false
	err := Execute("", func() error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatalf("expected callback to be executed")
	}
}

func TestExecuteDefaultNamespace(t *testing.T) {
	called := false
	err := Execute("default", func() error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatalf("expected callback to be executed")
	}
}

func TestExecuteInvalidNamespace(t *testing.T) {
	called := false
	err := Execute("namespace-that-does-not-exist", func() error {
		called = true
		return nil
	})
	if err == nil {
		t.Fatalf("expected error for missing namespace")
	}
	if called {
		t.Fatalf("callback should not be executed when namespace is invalid")
	}
}

func TestExecuteNilFunction(t *testing.T) {
	err := Execute("", nil)
	if err == nil {
		t.Fatalf("expected error for nil callback")
	}
}

func TestExecutePropagatesFunctionError(t *testing.T) {
	expected := errors.New("boom")
	err := Execute("", func() error {
		return expected
	})
	if !errors.Is(err, expected) {
		t.Fatalf("expected wrapped error %v, got %v", expected, err)
	}
}

func TestExecuteRecoversPanic(t *testing.T) {
	err := Execute("", func() error {
		panic("panic-test")
	})
	if err == nil {
		t.Fatalf("expected panic to be converted to error")
	}
	if !strings.Contains(err.Error(), "panic-test") {
		t.Fatalf("expected panic message in error, got %v", err)
	}
}
