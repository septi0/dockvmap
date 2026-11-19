<script lang="ts">
  import { link, push } from "svelte-spa-router";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import FileCode from "@lucide/svelte/icons/file-code";
  import HardDrive from "@lucide/svelte/icons/hard-drive";
  import Layers from "@lucide/svelte/icons/layers";
  import Pencil from "@lucide/svelte/icons/pencil";
  import ShieldCheck from "@lucide/svelte/icons/shield-check";
  import Trash2 from "@lucide/svelte/icons/trash-2";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import AppShell from "../lib/components/AppShell.svelte";
  import PageTitle from "../lib/components/PageTitle.svelte";
  import AsyncState from "../lib/components/AsyncState.svelte";
  import Button from "../lib/components/Button.svelte";
  import ConfirmDialog from "../lib/components/ConfirmDialog.svelte";
  import SearchInput from "../lib/components/SearchInput.svelte";
  import FilterBar from "../lib/components/FilterBar.svelte";
  import HostStatus from "../lib/components/hosts/HostStatus.svelte";
  import HostConnectModal from "../lib/components/hosts/HostConnectModal.svelte";
  import HostModal from "../lib/components/hosts/HostModal.svelte";
  import ContainerState from "../lib/components/hosts/ContainerState.svelte";
  import ContainerVersion from "../lib/components/hosts/ContainerVersion.svelte";
  import RedeployBanner from "../lib/components/hosts/RedeployBanner.svelte";
  import { deleteHost, getHost, trustHostAgent } from "../lib/api/hosts";
  import { errorMessage } from "../lib/api/client";
  import { toast } from "../lib/services/toast";
  import { capitalize, formatBytes, formatDate, formatRelativeTime, imageParts, shortDigest } from "../lib/utils/format";
  import { containerHref, formatPorts, redeployGroups } from "../lib/utils/hosts";
  import { createVisibilityPoller } from "../lib/utils/visibilityPoller";
  import type { HostConnection, HostContainer, HostDetails } from "../lib/api/types/hosts";

  const REFRESH_INTERVAL_MS = 15_000;
  const NOT_IN_STACK = "-";

  const SHOW_OPTIONS: {
    value: string;
    label: string;
    matches: (c: HostContainer) => boolean;
  }[] = [
    { value: "", label: "All containers", matches: () => true },
    { value: "running", label: "Running", matches: (c) => c.state === "running" },
    { value: "stopped", label: "Stopped", matches: (c) => c.state !== "running" },
    { value: "dockvmap", label: "Via DockVMap proxy", matches: (c) => !!c.tracking },
    { value: "behind", label: "Behind", matches: (c) => !!c.tracking?.needsUpdate },
    { value: "crashed", label: "Crashed", matches: (c) => c.recentlyCrashed },
  ];

  let { params }: { params: { id: string } } = $props();
  const hostId = $derived(Number(params.id));

  let details = $state<HostDetails | null>(null);
  let loading = $state(true);
  let error = $state<string | null>(null);
  let search = $state("");
  let show = $state("");
  let stack = $state("");
  let showEditModal = $state(false);
  let showTrustConfirm = $state(false);
  let showDeleteConfirm = $state(false);
  let actionError = $state<string | null>(null);
  let submitting = $state(false);
  let connection = $state<HostConnection | null>(null);
  let loadToken = 0;

  let host = $derived(details?.host ?? null);
  let hasContainers = $derived((details?.containers?.length ?? 0) > 0);

  let stackSizes = $derived.by(() => {
    const sizes = new Map<string, number>();

    for (const c of details?.containers ?? []) {
      const name = c.composeProject ?? NOT_IN_STACK;
      sizes.set(name, (sizes.get(name) ?? 0) + 1);
    }

    return sizes;
  });

  let stacks = $derived([...stackSizes.keys()].filter((name) => name !== NOT_IN_STACK).sort());

  let hostFacts = $derived(
    host
      ? [
          host.address,
          host.info.hostname !== host.name ? host.info.hostname : null,
          host.info.os,
          host.info.dockerVersion ? `Docker ${host.info.dockerVersion}` : null,
          host.info.architecture,
          host.info.cpus ? `${host.info.cpus} CPUs` : null,
          host.info.memoryBytes ? formatBytes(host.info.memoryBytes) : null,
          host.agentVersion ? `agent ${host.agentVersion}` : null,
          host.containerControl ? "control on" : null,
          host.agentFingerprint ? shortDigest(host.agentFingerprint) : null,
        ].filter((fact): fact is string => !!fact)
      : [],
  );

  let containers = $derived.by(() => {
    const term = search.trim().toLowerCase();
    const matchesShow = SHOW_OPTIONS.find((o) => o.value === show)?.matches ?? (() => true);

    return (details?.containers ?? [])
      .filter(
        (c) =>
          matchesShow(c) &&
          (!stack || (c.composeProject ?? NOT_IN_STACK) === stack) &&
          (!term ||
            [c.name, c.image, c.composeProject, c.tracking?.imageName].some((field) =>
              field?.toLowerCase().includes(term),
            )),
      )
      .sort((a, b) => a.name.localeCompare(b.name));
  });

  let currentContainers = $derived(host?.current ? (details?.containers ?? []) : []);
  let redeployCount = $derived(currentContainers.filter((c) => c.tracking?.needsUpdate).length);
  let redeploy = $derived(
    host ? redeployGroups(currentContainers.map((container) => ({ hostId: host.id, hostName: host.name, container }))) : [],
  );

  let filtersActive = $derived(!!search || !!show || !!stack);

  function clearFilters() {
    search = "";
    show = "";
    stack = "";
  }

  function cancelAction() {
    showTrustConfirm = false;
    showDeleteConfirm = false;
    actionError = null;
  }

  function showCompose() {
    if (!host) return;

    const { id, name, address, lastSeenAt } = host;
    connection = { id, name, address, lastSeenAt };
  }

  async function handleTrust() {
    if (!host) return;

    actionError = null;
    submitting = true;

    try {
      await trustHostAgent(host.id);
      showTrustConfirm = false;
      toast.success("Trusted the new agent.");
      load();
    } catch (err) {
      actionError = errorMessage(err, "Failed to trust the new agent");
    } finally {
      submitting = false;
    }
  }

  function handleSaved() {
    toast.success("Host saved.");
    load();
  }

  async function handleDelete() {
    if (!host) return;

    const { id, name } = host;
    actionError = null;
    submitting = true;

    try {
      await deleteHost(id);
      toast.success(`Host "${name}" deleted.`);
      push("/hosts");
    } catch (err) {
      actionError = errorMessage(err, "Failed to delete host");
    } finally {
      submitting = false;
    }
  }

  function closeConnection() {
    connection = null;
    load();
  }

  function openContainer(event: MouseEvent, name: string) {
    if ((event.target as HTMLElement).closest("a, button")) return;
    push(containerHref(hostId, name));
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
      error = errorMessage(err, "Failed to load the host");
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

{#snippet imageName(container: HostContainer)}
  {@const shown = container.tracking ? container.image.slice(container.image.indexOf("/") + 1) : container.image}
  {#each imageParts(shown) as part, index (index)}{part}<wbr />{/each}
{/snippet}

{#snippet imageInfo(container: HostContainer)}
  {@const tracking = container.tracking}
  <div class="image-cell" class:proxied={tracking?.imageId}>
    {#if tracking?.imageId}
      <a
        class="row-link"
        href={`/images/${tracking.imageId}`}
        title="{container.image}, pulled through the DockVMap proxy. Open the virtual image {tracking.imageName}."
        use:link>{@render imageName(container)}</a
      >
    {:else}
      <span
        title={tracking?.internalRegistry
          ? `${container.image}, pulled from the internal registry by its real name`
          : tracking
            ? `${container.image}, pulled through the DockVMap proxy`
            : undefined}
        >{@render imageName(container)}</span
      >
    {/if}
  </div>
  {#if host?.current && tracking}
    <ContainerVersion {tracking} />
  {/if}
{/snippet}

<PageTitle title={host ? host.name : "Host"} />

<AppShell>
  <a class="back-link" href="/hosts" use:link>
    <ArrowLeft size={14} strokeWidth={2} />
    Hosts
  </a>

  <AsyncState loading={loading && !details} {error}>
    {#if host && details}
      <div class="page-header">
        <div class="title-row">
          <HardDrive size={20} strokeWidth={1.75} />
          <h1>{host.name}</h1>
          <span class="title-status"><HostStatus {host} /></span>
        </div>
        <p class="subtitle subtitle-facts">
          {#if host.lastSeenAt}
            <span title={formatDate(host.lastSeenAt)}
              >last seen {formatRelativeTime(host.lastSeenAt)}</span
            >
          {:else}
            never connected
          {/if}
          {#if hostFacts.length > 0}· {hostFacts.join(" · ")}{/if}
        </p>
      </div>

      {#if host.agentUpdateNeeded}
        <p class="notice warning">
          <TriangleAlert size={16} strokeWidth={2} />
          <span class="notice-text"
            >This agent version doesn't work with this DockVMap version. Run the
            same version on both.
            {#if hasContainers}This list is from when it was last online.{/if}</span
          >
        </p>
      {:else if host.pollErrorKind === "identityChanged"}
        <p class="notice warning">
          <TriangleAlert size={16} strokeWidth={2} />
          <span class="notice-text"
            >The agent at {host.address} isn't the one DockVMap paired with, so
            DockVMap stopped reading it. If you reset or reinstalled the agent,
            trust the new one.
            {#if hasContainers}This list is from before the change.{/if}</span
          >
          <Button variant="secondary" size="sm" onclick={() => (showTrustConfirm = true)}>
            <ShieldCheck size={14} strokeWidth={2} />
            Trust new agent
          </Button>
        </p>
      {:else if host.pollErrorKind === "pairedElsewhere"}
        <p class="notice warning">
          <TriangleAlert size={16} strokeWidth={2} />
          <span class="notice-text"
            >The agent at {host.address} is paired with another DockVMap. To pair
            it with this one, delete the agent's data volume and start it again.</span
          >
        </p>
      {:else if !host.lastSeenAt}
        <p class="notice">
          <span class="notice-text"
            >DockVMap hasn't reached the agent at {host.address} yet. Start the
            agent on this host and allow that port from DockVMap; they pair at
            the next check.
            {#if host.pollError}<br />Last try: {host.pollError}{/if}</span
          >
          <Button variant="secondary" size="sm" onclick={showCompose}>
            <FileCode size={14} strokeWidth={2} />
            Compose file
          </Button>
        </p>
      {:else if !host.online}
        <p class="notice warning">
          <TriangleAlert size={16} strokeWidth={2} />
          <span class="notice-text"
            >This host went offline {formatRelativeTime(host.lastSeenAt)}.
            {#if host.pollError}Last try: {host.pollError}.{/if}
            {#if hasContainers}This list is from when it was last online.{/if}</span
          >
        </p>
      {:else if host.dockerError}
        <p class="notice warning">
          <TriangleAlert size={16} strokeWidth={2} />
          <span class="notice-text"
            >{capitalize(host.dockerError)}
            {#if hasContainers}<br />This list is from the last time the agent could read Docker.{/if}</span
          >
        </p>
      {/if}

      {#if redeployCount > 0}
        <RedeployBanner
          groups={redeploy}
          count={redeployCount}
          hostName={host.name}
          checked="Checked {formatRelativeTime(host.lastSeenAt)}"
        />
      {/if}

      {#if host.lastSeenAt}
        <div class="card section-card">
          <h2 class="heading-with-count">
            Containers <span class="muted heading-count"
              >{host.runningContainers} running, {host.stoppedContainers} stopped</span
            >
          </h2>

          <FilterBar active={filtersActive} onClear={clearFilters}>
            <SearchInput
              bind:value={search}
              placeholder="Search containers…"
              onSearch={() => {}}
              delay={0}
            />
            <div class="filter-field">
              <span class="filter-label">Show</span>
              <select
                class="input filter-control"
                class:is-active={show !== ""}
                bind:value={show}
              >
                {#each SHOW_OPTIONS as option (option.value)}
                  <option value={option.value}>{option.label}</option>
                {/each}
              </select>
            </div>
            {#if stacks.length > 0}
              <div class="filter-field">
                <span class="filter-label">Stack</span>
                <select
                  class="input filter-control"
                  class:is-active={stack !== ""}
                  bind:value={stack}
                >
                  <option value="">All stacks</option>
                  {#if stackSizes.has(NOT_IN_STACK)}
                    <option value={NOT_IN_STACK}
                      >Not in a stack ({stackSizes.get(NOT_IN_STACK)})</option
                    >
                  {/if}
                  {#each stacks as name (name)}
                    <option value={name}>{name} ({stackSizes.get(name)})</option>
                  {/each}
                </select>
              </div>
            {/if}
          </FilterBar>

          {#if containers.length === 0}
            <p class="muted">
              {filtersActive
                ? "No containers match these filters."
                : host.current
                  ? "No containers on this host."
                  : "No containers known yet."}
            </p>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr>
                    <th>Name</th>
                    <th>State</th>
                    <th class="phone-hidden">Image</th>
                    <th class="phone-hidden ports-cell">Ports</th>
                  </tr>
                </thead>
                <tbody>
                  {#each containers as container (container.id)}
                    <tr class="clickable" onclick={(event) => openContainer(event, container.name)}>
                      <td>
                        <span class="name-cell">
                          <a class="row-link container-name" href={containerHref(hostId, container.name)} use:link
                            >{container.name}</a
                          >
                          {#if container.composeProject}
                            {@const project = container.composeProject}
                            <button
                              type="button"
                              class="group-label"
                              title={`Part of the ${project} stack. Click to show only this stack.`}
                              onclick={() => (stack = project)}
                            >
                              <Layers size={12} strokeWidth={2} />
                              <span class="group-label-name">{project}</span>
                            </button>
                          {/if}
                        </span>
                        <div class="phone-only image-info">
                          {@render imageInfo(container)}
                        </div>
                      </td>
                      <td><ContainerState {container} /></td>
                      <td class="phone-hidden">{@render imageInfo(container)}</td>
                      <td class="phone-hidden ports-cell">
                        {#each formatPorts(container.ports) as port (port)}
                          <span class="port">{port}</span>
                        {/each}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </div>
      {/if}

      <div class="card section-card danger-card">
        <h2>Danger zone</h2>

        <div class="danger-action">
          <div class="danger-text">
            <strong>Edit host</strong>
            <p class="muted">
              Change its name, or the address DockVMap uses to reach the agent.
              The agent stays paired.
            </p>
          </div>
          <Button variant="secondary" size="sm" onclick={() => (showEditModal = true)}>
            <Pencil size={14} strokeWidth={2} />
            Edit
          </Button>
        </div>

        <div class="danger-action">
          <div class="danger-text">
            <strong>Delete host</strong>
            <p class="muted">
              It disappears from DockVMap. The agent keeps running until you
              remove it on the host, and stays paired with this DockVMap.
            </p>
          </div>
          <Button variant="danger" size="sm" onclick={() => (showDeleteConfirm = true)}>
            <Trash2 size={14} strokeWidth={2} />
            Delete
          </Button>
        </div>
      </div>
    {/if}
  </AsyncState>
</AppShell>

<ConfirmDialog
  open={showTrustConfirm}
  title="Trust new agent"
  message={`Trust the agent now running at ${host?.address ?? ""}? Do this only if you reset or reinstalled the agent on "${host?.name ?? ""}". DockVMap pairs with whichever agent answers at that address.`}
  confirmLabel="Trust"
  error={actionError}
  {submitting}
  onConfirm={handleTrust}
  onCancel={cancelAction}
/>

<ConfirmDialog
  open={showDeleteConfirm}
  title="Delete host"
  message={`Delete "${host?.name ?? ""}"? Its containers disappear from DockVMap. The agent on the host keeps running until you remove it there.`}
  confirmLabel="Delete"
  danger
  error={actionError}
  {submitting}
  onConfirm={handleDelete}
  onCancel={cancelAction}
/>

<HostConnectModal {connection} onClose={closeConnection} />

<HostModal
  open={showEditModal}
  {host}
  onClose={() => (showEditModal = false)}
  onSaved={handleSaved}
/>

<style>
  .notice {
    margin-bottom: var(--space-4);
  }

  .container-name {
    font-weight: 500;
  }

  .image-info {
    margin-top: var(--space-1);
  }

  .image-cell {
    margin-bottom: 2px;
    font-family: ui-monospace, monospace;
    font-size: 0.8125rem;
    color: var(--color-text-muted);
    overflow-wrap: break-word;
  }

  .image-cell.proxied {
    color: var(--color-accent);
  }

  .ports-cell {
    width: 1%;
  }

  .port {
    display: block;
    font-family: ui-monospace, monospace;
    font-size: 0.8125rem;
    white-space: nowrap;
  }
</style>
