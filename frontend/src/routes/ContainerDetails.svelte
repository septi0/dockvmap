<script lang="ts">
  import { link, push } from "svelte-spa-router";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import ContainerIcon from "@lucide/svelte/icons/container";
  import Play from "@lucide/svelte/icons/play";
  import RotateCw from "@lucide/svelte/icons/rotate-cw";
  import Square from "@lucide/svelte/icons/square";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import AppShell from "../lib/components/AppShell.svelte";
  import PageTitle from "../lib/components/PageTitle.svelte";
  import AsyncState from "../lib/components/AsyncState.svelte";
  import Button from "../lib/components/Button.svelte";
  import ConfirmDialog from "../lib/components/ConfirmDialog.svelte";
  import CopyButton from "../lib/components/CopyButton.svelte";
  import DetailRow from "../lib/components/DetailRow.svelte";
  import ContainerState from "../lib/components/hosts/ContainerState.svelte";
  import ContainerVersion from "../lib/components/hosts/ContainerVersion.svelte";
  import { getHost, runContainerAction } from "../lib/api/hosts";
  import { errorMessage } from "../lib/api/client";
  import { toast } from "../lib/services/toast";
  import { capitalize, formatDate, formatRelativeTime, imageParts } from "../lib/utils/format";
  import {
    CONTAINER_ACTIONS,
    containerActions,
    containerHref,
    controlBlock,
    formatPorts,
    redeployCommand,
  } from "../lib/utils/hosts";
  import { createVisibilityPoller } from "../lib/utils/visibilityPoller";
  import type { ContainerAction, HostDetails } from "../lib/api/types/hosts";

  const REFRESH_INTERVAL_MS = 15_000;
  const SHORT_ID_LENGTH = 12;

  const ACTION_DONE: Record<ContainerAction, string> = {
    start: "Started",
    stop: "Stopped",
    restart: "Restarted",
  };

  let { params }: { params: { id: string; name: string } } = $props();
  const hostId = $derived(Number(params.id));
  const name = $derived(params.name);

  let details = $state<HostDetails | null>(null);
  let loading = $state(true);
  let error = $state<string | null>(null);
  let confirming = $state<ContainerAction | null>(null);
  let running = $state<ContainerAction | null>(null);
  let actionError = $state<string | null>(null);
  let loadToken = 0;

  let host = $derived(details?.host ?? null);
  let container = $derived(details?.containers.find((c) => c.name === name) ?? null);
  let block = $derived(host ? controlBlock(host) : null);
  let actions = $derived(container ? containerActions(container) : []);
  let command = $derived(host?.current && container ? redeployCommand(container) : null);

  let stackMembers = $derived(
    container?.composeProject
      ? (details?.containers ?? [])
          .filter((c) => c.composeProject === container.composeProject && c.name !== container.name)
          .sort((a, b) => a.name.localeCompare(b.name))
      : [],
  );

  let confirmMessage = $derived.by(() => {
    if (!container || !host) return "";

    if (confirming === "restart") {
      return `Restart "${container.name}" on ${host.name}? It's unavailable until it starts again.`;
    }

    return container.restartPolicy === "always"
      ? `Stop "${container.name}" on ${host.name}? Its restart policy is always, so it starts again when Docker or the host restarts.`
      : `Stop "${container.name}" on ${host.name}? It stays stopped until you start it again.`;
  });

  function request(action: ContainerAction) {
    actionError = null;

    if (action === "start") {
      run(action);
    } else {
      confirming = action;
    }
  }

  async function run(action: ContainerAction) {
    if (!host || !container) return;

    const { id, name: containerName } = container;
    running = action;
    actionError = null;

    try {
      await runContainerAction(host.id, id, action);
      confirming = null;
      toast.success(`${ACTION_DONE[action]} ${containerName}.`);
      await load();
    } catch (err) {
      actionError = capitalize(errorMessage(err, `Failed to ${action} the container`));
    } finally {
      running = null;
    }
  }

  function cancelAction() {
    confirming = null;
    actionError = null;
  }

  function openContainer(event: MouseEvent, containerName: string) {
    if ((event.target as HTMLElement).closest("a, button")) return;
    push(containerHref(hostId, containerName));
  }

  async function load() {
    const requestId = ++loadToken;
    error = null;

    try {
      const result = await getHost(hostId);
      if (requestId !== loadToken) return;
      details = result;
    } catch (err) {
      if (requestId !== loadToken) return;
      error = errorMessage(err, "Failed to load the container");
    } finally {
      if (requestId === loadToken) loading = false;
    }
  }

  $effect(() => {
    hostId;
    details = null;
    loading = true;

    return createVisibilityPoller({
      tick: load,
      intervalMs: REFRESH_INTERVAL_MS,
    }).start();
  });
</script>

<PageTitle title={container ? container.name : "Container"} />

<AppShell>
  <a class="back-link" href={`/hosts/${hostId}`} use:link>
    <ArrowLeft size={14} strokeWidth={2} />
    {host?.name ?? "Host"}
  </a>

  <AsyncState loading={loading && !details} {error}>
    {#if host && !container}
      <div class="card section-card">
        <p class="muted gone">
          No container named <strong>{name}</strong> on {host.name}. It may have been removed or renamed.
        </p>
      </div>
    {:else if host && container}
      <div class="list-header detail-header">
        <div>
          <div class="title-row">
            <ContainerIcon size={20} strokeWidth={1.75} />
            <h1>{container.name}</h1>
            <span class="title-status"><ContainerState {container} /></span>
          </div>
          <p class="subtitle subtitle-facts">
            on <a class="link" href={`/hosts/${host.id}`} use:link>{host.name}</a>
            {#if host.lastSeenAt}
              · <span title={formatDate(host.lastSeenAt)}>checked {formatRelativeTime(host.lastSeenAt)}</span>
            {/if}
          </p>
        </div>
        {#if !block}
          <div class="header-actions">
            {#each CONTAINER_ACTIONS as action (action)}
              <Button
                variant={action === "stop" ? "danger" : "secondary"}
                size="sm"
                disabled={running !== null || !actions.includes(action)}
                onclick={() => request(action)}
              >
                {#if action === "start"}
                  <Play size={14} strokeWidth={2} />
                  {running === "start" ? "Starting…" : "Start"}
                {:else if action === "restart"}
                  <RotateCw size={14} strokeWidth={2} />
                  Restart
                {:else}
                  <Square size={14} strokeWidth={2} />
                  Stop
                {/if}
              </Button>
            {/each}
          </div>
        {/if}
      </div>

      {#if block}
        <p class="section-hint muted">
          {#if block === "off"}
            Start, stop and restart are off on this host's agent. Turn them on with
            <code class="inline-code">DOCKVMAP_AGENT_ALLOW_CONTROL=true</code> in the agent's compose file.
          {:else if block === "agentUpdate"}
            Update the agent on this host to start, stop and restart containers here.
          {:else if block === "offline"}
            The host is offline. This is the container's last known state.
          {:else}
            The agent can't read Docker. This is the container's last known state.
          {/if}
        </p>
      {/if}

      {#if actionError && !confirming}
        <p class="error action-error">
          <TriangleAlert size={16} strokeWidth={2} />
          {actionError}
        </p>
      {/if}

      <div class="card section-card">
        <h2>Container</h2>
        {#if container.createdAt}
          <DetailRow label="Created">
            <span title={formatDate(container.createdAt)}>{formatRelativeTime(container.createdAt)}</span>
          </DetailRow>
        {/if}
        {#if container.restartPolicy}
          <DetailRow label="Restart policy">{container.restartPolicy}</DetailRow>
        {/if}
        {#if container.restartCount > 0}
          <DetailRow label="Restarted">
            <span title="Times Docker restarted it because of its restart policy"
              >{container.restartCount} {container.restartCount === 1 ? "time" : "times"}</span
            >
          </DetailRow>
        {/if}
        {#if container.ports.length > 0}
          <DetailRow label="Ports">
            {#each formatPorts(container.ports) as port (port)}
              <span class="mono port">{port}</span>
            {/each}
          </DetailRow>
        {/if}
        <DetailRow label="Container ID">
          <span class="mono" title={container.id}>{container.id.slice(0, SHORT_ID_LENGTH)}</span>
        </DetailRow>
      </div>

      <div class="card section-card">
        <h2>Image</h2>
        <DetailRow label="Image">
          <span class="mono">{#each imageParts(container.image) as part, index (index)}{part}<wbr />{/each}</span>
        </DetailRow>
        {#if container.tracking?.imageId}
          <DetailRow label="Virtual image">
            <a class="link" href={`/images/${container.tracking.imageId}`} use:link>{container.tracking.imageName}</a>
          </DetailRow>
        {/if}
        {#if container.tracking && host.current}
          <DetailRow label="Version"><ContainerVersion tracking={container.tracking} showCurrent /></DetailRow>
        {/if}
        {#if command}
          <DetailRow label="Redeploy">
            <div class="command-row">
              <code class="command">{command}</code>
              <CopyButton
                text={command}
                label="Copy the command, then run it on {host.name}"
                copiedMessage="Command copied. Run it on {host.name}."
              />
            </div>
          </DetailRow>
        {/if}
      </div>

      {#if container.composeProject}
        <div class="card section-card">
          <h2>Stack</h2>
          <DetailRow label="Name">{container.composeProject}</DetailRow>
          {#if container.composeService}
            <DetailRow label="Service">{container.composeService}</DetailRow>
          {/if}
          {#if container.composeWorkingDir}
            <DetailRow label="Folder"><span class="mono">{container.composeWorkingDir}</span></DetailRow>
          {/if}
          {#if stackMembers.length > 0}
            <div class="table-wrap members">
              <table class="table">
                <thead>
                  <tr>
                    <th>Other containers</th>
                    <th>State</th>
                  </tr>
                </thead>
                <tbody>
                  {#each stackMembers as member (member.id)}
                    <tr class="clickable" onclick={(event) => openContainer(event, member.name)}>
                      <td>
                        <a class="row-link member-name" href={containerHref(hostId, member.name)} use:link
                          >{member.name}</a
                        >
                        {#if member.composeService}<span class="muted member-service">{member.composeService}</span>{/if}
                      </td>
                      <td><ContainerState container={member} /></td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </div>
      {/if}
    {/if}
  </AsyncState>
</AppShell>

<ConfirmDialog
  open={confirming !== null}
  title={confirming === "restart" ? "Restart container" : "Stop container"}
  message={confirmMessage}
  confirmLabel={confirming === "restart" ? "Restart" : "Stop"}
  danger={confirming === "stop"}
  error={actionError}
  submitting={running !== null}
  onConfirm={() => confirming && run(confirming)}
  onCancel={cancelAction}
/>

<style>
  .action-error {
    margin-bottom: var(--space-4);
  }

  .gone {
    margin: 0;
  }

  .port {
    display: block;
  }

  .members {
    margin-top: var(--space-4);
  }

  .member-name {
    font-weight: 500;
  }

  .member-service {
    margin-left: var(--space-2);
    font-size: 0.8125rem;
  }
</style>
