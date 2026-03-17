//go:build linux

package netns

import (
	"errors"
	"fmt"
	"runtime"

	vishnetns "github.com/vishvananda/netns"
)

const restoreAttempts = 3

// Execute runs fn in the target network namespace and always attempts to restore
// the original namespace before returning.
func Execute(namespace string, fn func() error) (err error) {
	if fn == nil {
		return fmt.Errorf("namespace callback cannot be nil")
	}
	defer func() {
		if r := recover(); r != nil {
			err = errors.Join(err, fmt.Errorf("panic while executing in namespace %s: %v", namespace, r))
		}
	}()
	if namespace == "" || namespace == "default" {
		return fn()
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	originalNS, err := vishnetns.Get()
	if err != nil {
		return fmt.Errorf("get current namespace: %w", err)
	}
	defer originalNS.Close()

	targetNS, err := vishnetns.GetFromName(namespace)
	if err != nil {
		return fmt.Errorf("get target namespace %s: %w", namespace, err)
	}
	defer targetNS.Close()

	if err := vishnetns.Set(targetNS); err != nil {
		return fmt.Errorf("set target namespace %s: %w", namespace, err)
	}

	defer func() {
		if restoreErr := restoreNamespace(originalNS); restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("restore original namespace: %w", restoreErr))
		}
	}()

	return fn()
}

func restoreNamespace(original vishnetns.NsHandle) error {
	var lastErr error
	for i := 0; i < restoreAttempts; i++ {
		if err := vishnetns.Set(original); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return fmt.Errorf("restore failed after %d attempts: %w", restoreAttempts, lastErr)
}
