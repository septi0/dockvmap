package service

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/septi0/dockvmap/internal/agentapi"
)

var webContainerID = strings.Repeat("ab", 32)

func (f *hostFixture) reportControl(id int64, control *bool) {
	f.t.Helper()

	web := container(webContainerID, "web-1", "nginx:1.27", "sha256:nginx")
	web.RestartPolicy, web.RestartCount = "always", 4
	containers := []agentapi.Container{web}

	f.send(id, agentapi.Report{
		ProtocolVersion: agentapi.ProtocolVersion,
		AgentVersion:    "v1.15.0",
		Fingerprint:     "control-" + controlText(control),
		Host:            agentapi.HostInfo{Hostname: "srv"},
		Containers:      containers,
		Control:         control,
	})
}

func controlText(control *bool) string {
	switch {
	case control == nil:
		return "unknown"
	case *control:
		return "on"
	}

	return "off"
}

func TestContainerActionNeedsControlOnTheAgent(t *testing.T) {
	f := newHostFixture(t)
	id, address := f.addHost("srv")
	off, on := false, true

	cases := []struct {
		control *bool
		want    string
	}{
		{nil, "update the agent on srv"},
		{&off, "control is off on its agent"},
	}

	for _, c := range cases {
		f.reportControl(id, c.control)

		err := f.hosts.ContainerAction(f.ctx, id, webContainerID, "stop")

		if !errors.Is(err, ErrContainerControlUnavailable) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("control %v: err = %v, want %q", c.control, err, c.want)
		}
	}

	f.reportControl(id, &on)

	if host := f.host(id); host.ContainerControl == nil || !*host.ContainerControl {
		t.Fatalf("container control = %v, want stored as on", host.ContainerControl)
	}

	if agent := f.agents.agent(address); len(agent.actions) != 0 {
		t.Fatalf("actions = %v, want none sent while control is unavailable", agent.actions)
	}
}

func TestContainerActionRunsOnTheAgentAndIsAudited(t *testing.T) {
	f := newHostFixture(t)
	id, address := f.addHost("srv")
	on := true

	f.reportControl(id, &on)
	snapshots := f.agents.agent(address).snapshots

	if err := f.hosts.ContainerAction(f.ctx, id, webContainerID, "restart"); err != nil {
		t.Fatalf("restart: %v", err)
	}

	agent := f.agents.agent(address)

	if !slices.Equal(agent.actions, []string{"restart " + webContainerID}) || agent.snapshots != snapshots+1 {
		t.Fatalf("actions = %v, snapshots %d -> %d, want the restart sent and the host read again", agent.actions, snapshots, agent.snapshots)
	}

	if f.audit.count(AuditTypeContainerRestarted) != 1 {
		t.Fatalf("audit = %v, want one CONTAINER_RESTARTED", f.audit.types)
	}

	containers, err := f.store.ListHostContainers(f.ctx, id)

	if err != nil || len(containers) != 1 || containers[0].RestartPolicy == nil || *containers[0].RestartPolicy != "always" || containers[0].RestartCount != 4 {
		t.Fatalf("containers = %+v, err = %v, want the restart policy and count stored", containers, err)
	}

	f.agents.change(address, func(a *fakeAgent) {
		a.actionErr = errors.New("Bind for 0.0.0.0:8080 failed: port is already allocated")
	})

	var actionErr *ContainerActionError

	if err := f.hosts.ContainerAction(f.ctx, id, webContainerID, "start"); !errors.As(err, &actionErr) || !strings.Contains(err.Error(), "port is already allocated") {
		t.Fatalf("err = %v, want the agent's error passed on", err)
	}

	if f.audit.count(AuditTypeContainerStarted) != 0 {
		t.Fatal("a failed start must not be audited")
	}
}

func TestContainerActionRefusesWhatItCantCheck(t *testing.T) {
	f := newHostFixture(t)
	id, address := f.addHost("srv")
	on := true

	f.reportControl(id, &on)

	refused := map[error]struct {
		id, action string
	}{
		ErrInvalidContainerAction: {webContainerID, "kill"},
		ErrContainerNotFound:      {strings.Repeat("cd", 32), "stop"},
	}

	for want, call := range refused {
		if err := f.hosts.ContainerAction(f.ctx, id, call.id, call.action); !errors.Is(err, want) {
			t.Errorf("%s %s: err = %v, want %v", call.action, call.id, err, want)
		}
	}

	if err := f.hosts.ContainerAction(f.ctx, id, "web-1", "stop"); !errors.Is(err, ErrInvalidContainerAction) {
		t.Errorf("a name instead of an id: err = %v", err)
	}

	f.unreachable(id)
	f.clock.advance(f.hosts.offlineAfter + 1)

	if err := f.hosts.ContainerAction(f.ctx, id, webContainerID, "stop"); !errors.Is(err, ErrContainerControlUnavailable) {
		t.Errorf("offline host: err = %v", err)
	}

	if agent := f.agents.agent(address); len(agent.actions) != 0 {
		t.Fatalf("actions = %v, want none", agent.actions)
	}
}
