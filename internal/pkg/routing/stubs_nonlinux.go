//go:build !linux

package routing

import (
	"fmt"

	"go.uber.org/zap"
)

func NewRouteManager(options *ManagerOptions) (RouteManager, error) {
	return nil, fmt.Errorf("route manager is only supported on linux")
}

func NewForwardManager(logger *zap.Logger) (ForwardManager, error) {
	return nil, fmt.Errorf("forward manager is only supported on linux")
}

func NewNamespaceRouteManager(logger *zap.Logger) (NamespaceRouteManager, error) {
	return nil, fmt.Errorf("namespace route manager is only supported on linux")
}
