//go:build linux

package core

import (
	"context"
	"fmt"
	"strings"

	"isoguard/internal/model"
	"isoguard/internal/pkg/routing"
	"isoguard/internal/pkg/utils"
)

const (
	resourceKindNamespace   = "namespace"
	resourceKindVethPair    = "veth_pair"
	resourceKindWGDevice    = "wg_device"
	resourceKindPortForward = "port_forward"
)

func (o *Orchestrator) registerResourcesFromStore() {
	for _, group := range o.store.GetGroups() {
		if err := o.registerGroupResources(group); err != nil {
			o.logger.Warn("Failed to register group resources", "group", group.ID, "error", err)
		}
	}
}

func (o *Orchestrator) registerGroupResources(group model.Group) error {
	if group.Namespace != "" {
		nsName := group.Namespace
		if err := o.resourceRegistry.Register(resourceKindNamespace, nsName, func(context.Context) error {
			return o.wgManager.GetNamespaceManager().DeleteNamespace(nsName)
		}); err != nil {
			return err
		}
	}

	if group.Interface != "" {
		ifaceName := group.Interface
		if err := o.resourceRegistry.Register(resourceKindWGDevice, ifaceName, func(ctx context.Context) error {
			return o.wgManager.DeleteDevice(ctx, ifaceName)
		}); err != nil {
			return err
		}
	}

	netID := utils.GroupNetworkIDFromInterface(group.Interface, group.ID)
	if netID != "" {
		vethName := "isoh-" + netID
		if err := o.resourceRegistry.Register(resourceKindVethPair, vethName, func(ctx context.Context) error {
			return o.vethManager.DeleteVethPair(ctx, vethName)
		}); err != nil {
			return err
		}
	}

	if group.ListenPort > 0 {
		targetIP := strings.Split(group.BridgeNSIP, "/")[0]
		if targetIP != "" {
			pfID := fmt.Sprintf("udp:%d->%s:%d", group.ListenPort, targetIP, group.ListenPort)
			portForward := &routing.PortForwardConfig{
				Protocol:      "udp",
				SourcePort:    group.ListenPort,
				TargetAddress: targetIP,
				TargetPort:    group.ListenPort,
			}
			if err := o.resourceRegistry.Register(resourceKindPortForward, pfID, func(context.Context) error {
				return o.forwardManager.DeletePortForward(portForward)
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
