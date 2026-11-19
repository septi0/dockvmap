<script lang="ts">
  import UserRound from "@lucide/svelte/icons/user-round";
  import Pencil from "@lucide/svelte/icons/pencil";
  import KeyRound from "@lucide/svelte/icons/key-round";
  import LogOut from "@lucide/svelte/icons/log-out";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import AppShell from "../lib/components/AppShell.svelte";
  import PageTitle from "../lib/components/PageTitle.svelte";
  import AsyncState from "../lib/components/AsyncState.svelte";
  import ConfirmDialog from "../lib/components/ConfirmDialog.svelte";
  import DetailRow from "../lib/components/DetailRow.svelte";
  import Button from "../lib/components/Button.svelte";
  import ChangePasswordModal from "../lib/components/ChangePasswordModal.svelte";
  import ChangeEmailModal from "../lib/components/ChangeEmailModal.svelte";
  import DeviceIcon from "../lib/components/DeviceIcon.svelte";
  import { onMount } from "svelte";
  import { updatePreferences } from "../lib/api/users";
  import { getSMTPStatus } from "../lib/api/system";
  import { listSessions, invalidateSession } from "../lib/api/sessions";
  import { errorMessage } from "../lib/api/client";
  import { auth } from "../lib/services/auth";
  import { formatDate } from "../lib/utils/format";
  import { parseUserAgent } from "../lib/utils/userAgent";
  import type { Session } from "../lib/api/types/sessions";
  import type { NotifyLevel } from "../lib/api/types/auth";

  let initial = $derived($auth.user?.username?.[0]?.toUpperCase() ?? "?");

  let showEmailModal = $state(false);

  let notifyLevel = $state<NotifyLevel>($auth.user?.notifyLevel ?? "all");
  let notifyError = $state<string | null>(null);
  let notifySubmitting = $state(false);

  const notifyLevelOptions: { value: NotifyLevel; label: string }[] = [
    { value: "all", label: "Any new or removed tag" },
    { value: "upgrades", label: "Only when an upgrade is available" },
    { value: "none", label: "Never" },
  ];

  let showPasswordModal = $state(false);

  let smtpEnabled = $state(true);

  let sessions = $state<Session[]>([]);
  let sessionsLoading = $state(true);
  let sessionsLoaded = $state(false);
  let sessionsError = $state<string | null>(null);
  let sessionsLoadToken = 0;

  let revokingSession = $state<Session | null>(null);
  let revokeError = $state<string | null>(null);
  let revokeSubmitting = $state(false);

  onMount(async () => {
    try {
      const status = await getSMTPStatus();
      smtpEnabled = status.enabled;
    } catch {}
  });

  onMount(loadSessions);

  async function loadSessions() {
    const requestId = ++sessionsLoadToken;
    sessionsLoading = true;
    sessionsError = null;

    try {
      const result = await listSessions();
      if (requestId !== sessionsLoadToken) return;
      sessions = result.sessions;
    } catch (err) {
      if (requestId !== sessionsLoadToken) return;
      sessionsError = errorMessage(err, "Failed to load sessions");
    } finally {
      if (requestId === sessionsLoadToken) {
        sessionsLoading = false;
        sessionsLoaded = true;
      }
    }
  }

  function confirmRevoke(session: Session) {
    revokeError = null;
    revokingSession = session;
  }

  function cancelRevoke() {
    revokingSession = null;
    revokeError = null;
  }

  async function handleRevokeConfirm() {
    if (!revokingSession) return;

    revokeSubmitting = true;
    revokeError = null;

    try {
      await invalidateSession(revokingSession.id);
      revokingSession = null;
      await loadSessions();
    } catch (err) {
      revokeError = errorMessage(err, "Failed to sign out the session");
    } finally {
      revokeSubmitting = false;
    }
  }

  async function handleEmailSaved() {
    await auth.refresh();
  }

  async function handleNotifyChange() {
    const previous = $auth.user?.notifyLevel ?? "all";
    const next = notifyLevel;
    notifyError = null;
    notifySubmitting = true;

    try {
      await updatePreferences({ notifyLevel: next });
      await auth.refresh();
    } catch (err) {
      notifyLevel = previous;
      notifyError =
        errorMessage(err, "Failed to update notification preference");
    } finally {
      notifySubmitting = false;
    }
  }
</script>

<PageTitle title="Profile" />

<AppShell>
  <div class="page-header">
    <div class="title-row">
      <UserRound size={20} strokeWidth={1.75} />
      <h1>Profile</h1>
    </div>
    <p class="subtitle">
      Manage your account details and notification preferences.
    </p>
  </div>

  <div class="card section-card">
    <div class="profile-header">
      <span class="profile-avatar">{initial}</span>
      <div class="profile-identity">
        <h2 class="profile-username">{$auth.user?.username}</h2>
        <p class="profile-email">{$auth.user?.email}</p>
      </div>
      <div class="profile-actions">
        <Button
          variant="secondary"
          size="sm"
          onclick={() => (showEmailModal = true)}
        >
          <Pencil size={14} strokeWidth={2} />
          Edit email
        </Button>
        <Button
          variant="secondary"
          size="sm"
          onclick={() => (showPasswordModal = true)}
        >
          <KeyRound size={14} strokeWidth={2} />
          Change password
        </Button>
      </div>
    </div>
  </div>

  <div class="card section-card">
    <h2>Preferences</h2>

    <DetailRow label="Tag alert emails">
      <div class="detail-cell">
        {#if notifyError}
          <p class="error">
            <TriangleAlert size={16} strokeWidth={2} />
            {notifyError}
          </p>
        {/if}

        <label class="field">
          <span class="field-label"
            >Email me about tag changes for my virtual images</span
          >
          <select
            class="input"
            bind:value={notifyLevel}
            disabled={notifySubmitting}
            onchange={handleNotifyChange}
          >
            {#each notifyLevelOptions as option (option.value)}
              <option value={option.value}>{option.label}</option>
            {/each}
          </select>
        </label>

        {#if notifyLevel !== "none" && !smtpEnabled}
          <p class="warning-text">
            <TriangleAlert size={14} strokeWidth={2} />
            SMTP is not configured, so tag alert emails won't be sent until
            an administrator sets it up.
          </p>
        {/if}
      </div>
    </DetailRow>
  </div>

  <div class="card section-card">
    <h2>Active sessions</h2>
    <p class="section-hint muted">
      Devices currently signed in to your account. You can sign out any session
      except the one you're using right now.
    </p>

    <AsyncState
      loading={sessionsLoading && !sessionsLoaded}
      busy={sessionsLoading && sessionsLoaded}
      error={sessionsError}
      empty={sessions.length === 0}
      emptyMessage="No active sessions."
      emptyVariant="text"
    >
      {#snippet loadingState()}
        <ul class="item-list">
          {#each Array.from({ length: 3 }) as _, i (i)}
            <li>
              <div class="session-row">
                <div class="item-main">
                  <span class="item-title session-ident">
                    <span class="skeleton-bar ph-icon"></span>
                    <span class="skeleton-bar ph-ident"></span>
                  </span>
                  <span class="skeleton-bar ph-sub"></span>
                </div>
                <span class="skeleton-bar ph-action"></span>
              </div>
            </li>
          {/each}
        </ul>
      {/snippet}

      <ul class="item-list">
        {#each sessions as session (session.id)}
          {@const ua = parseUserAgent(session.userAgent)}
          <li>
            <div class="session-row">
              <div class="item-main">
                <span
                  class="item-title session-ident"
                  title={session.userAgent || undefined}
                >
                  <span class="icon"><DeviceIcon device={ua.device} /></span>
                  {ua.label} · {session.ip || "Unknown IP"}
                </span>
                <span class="item-sub muted">
                  Signed in {formatDate(session.createdAt)} · expires {formatDate(
                    session.expiresAt,
                  )}
                </span>
              </div>
              {#if session.current}
                <span class="muted current-session">This session</span>
              {:else}
                <button
                  type="button"
                  class="icon-button danger"
                  onclick={() => confirmRevoke(session)}
                  title="Sign out this session"
                  aria-label={`Sign out ${ua.label}`}
                >
                  <LogOut size={16} strokeWidth={1.75} />
                </button>
              {/if}
            </div>
          </li>
        {/each}
      </ul>
    </AsyncState>
  </div>
</AppShell>

<ChangeEmailModal
  open={showEmailModal}
  currentEmail={$auth.user?.email ?? ""}
  onClose={() => (showEmailModal = false)}
  onSaved={handleEmailSaved}
/>

<ChangePasswordModal
  open={showPasswordModal}
  onClose={() => (showPasswordModal = false)}
/>

<ConfirmDialog
  open={revokingSession !== null}
  title="Sign out session"
  message="Sign out this session? Whoever is using it will need to sign in again."
  confirmLabel="Sign out"
  danger
  error={revokeError}
  submitting={revokeSubmitting}
  onConfirm={handleRevokeConfirm}
  onCancel={cancelRevoke}
/>

<style>
  .current-session {
    font-size: 0.8125rem;
    white-space: nowrap;
  }

  .profile-header {
    display: flex;
    align-items: center;
    gap: var(--space-4);
  }

  .profile-avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 56px;
    height: 56px;
    border-radius: var(--radius-full);
    background: var(--color-accent-muted-bg);
    color: var(--color-accent);
    font-size: 1.25rem;
    font-weight: 600;
  }

  .profile-identity {
    flex: 1;
    min-width: 0;
  }

  .profile-username {
    margin: 0;
    font-size: 1.125rem;
  }

  .profile-email {
    margin: var(--space-1) 0 0;
    color: var(--color-text-muted);
    font-size: 0.875rem;
  }

  .profile-actions {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    flex-shrink: 0;
  }

  .session-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: 1px solid var(--color-border);
  }

  .session-ident {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .session-ident .icon {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--color-text-muted);
  }

  li:last-child .session-row {
    border-bottom: none;
  }

  .ph-icon {
    width: 16px;
    height: 16px;
  }

  .ph-ident {
    width: 190px;
    height: 0.875rem;
  }

  .ph-sub {
    width: 250px;
    height: 0.8125rem;
  }

  .ph-action {
    width: 64px;
    height: 1.625rem;
    border-radius: var(--radius-md);
  }
</style>
