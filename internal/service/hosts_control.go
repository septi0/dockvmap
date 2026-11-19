package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/septi0/dockvmap/internal/agentapi"
	"github.com/septi0/dockvmap/internal/model"
)

const ContainerActionTimeout = agentapi.ContainerActionTimeout + 15*time.Second

var (
	ErrInvalidContainerAction      = errors.New("invalid container action")
	ErrContainerNotFound           = errors.New("no such container")
	ErrContainerControlUnavailable = errors.New("can't control containers on this host")
)

var containerActionAuditTypes = map[string]string{
	"start":   AuditTypeContainerStarted,
	"stop":    AuditTypeContainerStopped,
	"restart": AuditTypeContainerRestarted,
}

type ContainerActionError struct {
	Err error
}

func (e *ContainerActionError) Error() string {
	return e.Err.Error()
}

func (e *ContainerActionError) Unwrap() error {
	return e.Err
}

type auditContainerData struct {
	Name string `json:"name"`
	Host string `json:"host"`
}

func (h *Hosts) ContainerAction(ctx context.Context, hostID int64, containerID, action string) error {
	if !slices.Contains(agentapi.ContainerActions, action) || !agentapi.ValidContainerID(containerID) {
		return fmt.Errorf("%w: the action must be start, stop or restart on a 64 character container id", ErrInvalidContainerAction)
	}

	host, err := h.getHost(ctx, hostID)

	if err != nil {
		return err
	}

	if err := controlAvailable(host); err != nil {
		return err
	}

	containers, err := h.store.ListHostContainers(ctx, hostID)

	if err != nil {
		return err
	}

	index := slices.IndexFunc(containers, func(c model.HostContainer) bool { return c.ContainerID == containerID })

	if index < 0 {
		return fmt.Errorf("%w on %s now", ErrContainerNotFound, host.Name)
	}

	name := containers[index].Name
	ctx = context.WithoutCancel(ctx)
	actionCtx, cancel := context.WithTimeout(ctx, ContainerActionTimeout)
	defer cancel()

	if err := h.agents.ContainerAction(actionCtx, host.Address, *host.AgentFingerprint, h.proxyHost, containerID, action); err != nil {
		return &ContainerActionError{Err: err}
	}

	recordAudit(ctx, h.audit, containerActionAuditTypes[action], auditContainerData{Name: name, Host: host.Name})

	if err := h.poll(ctx, hostID, 0, livePollTimeout); err != nil {
		slog.Warn("reading the host after a container action failed", "host", host.Name, "error", err)
	}

	return nil
}

func controlAvailable(host *model.Host) error {
	switch {
	case !host.Current() || host.AgentFingerprint == nil:
		return fmt.Errorf("%w: %s is offline or its agent can't read Docker", ErrContainerControlUnavailable, host.Name)
	case host.ContainerControl == nil:
		return fmt.Errorf("%w: update the agent on %s to start, stop and restart containers", ErrContainerControlUnavailable, host.Name)
	case !*host.ContainerControl:
		return fmt.Errorf("%w: control is off on its agent", ErrContainerControlUnavailable)
	}

	return nil
}
