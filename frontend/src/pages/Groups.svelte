<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";
  import { showAlert } from "../stores/dialogStore.js";

  const dispatch = createEventDispatcher();

  let groups = [];
  let loading = true;
  let showCreate = false;
  let newTitle = "";
  let newDescription = "";
  let creating = false;
  let createError = "";
  let ws = null;
  let destroyed = false;

  function connectWS() {
    ws = new WebSocket("ws://localhost:8080/ws");
    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      if (data.type === "group_membership_update") loadGroups();
    };
    ws.onclose = () => {
      if (!destroyed) setTimeout(connectWS, 2000);
    };
  }

  async function loadGroups() {
    try {
      groups = await api("/groups");
      if (!Array.isArray(groups)) groups = [];
    } catch (e) {
      console.error(e);
      groups = [];
    } finally {
      loading = false;
    }
  }

  async function createGroup() {
    if (!newTitle.trim() || creating) return;
    creating = true;
    createError = "";
    try {
      await api("/groups", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: newTitle, description: newDescription }),
      });
      newTitle = "";
      newDescription = "";
      showCreate = false;
      loadGroups();
    } catch (e) {
      createError = e.message || "Could not create group.";
    } finally {
      creating = false;
    }
  }

  async function requestJoin(groupId) {
    try {
      await api("/group-join", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId }),
      });
      loadGroups();
    } catch (e) {
      showAlert(e.message);
    }
  }

  async function respondInvite(groupId, action) {
    try {
      const me = await api("/me");
      await api("/group-respond", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, targetId: me.id, action }),
      });
      loadGroups();
    } catch (e) {
      showAlert(e.message);
    }
  }

  function openGroup(groupId) {
    dispatch("openGroup", groupId);
  }

  function cancelCreate() {
    showCreate = false;
    newTitle = "";
    newDescription = "";
    createError = "";
  }

  onMount(() => {
    loadGroups();
    connectWS();
  });

  onDestroy(() => {
    destroyed = true;
    if (ws) {
      ws.onclose = null;
      ws.close();
    }
  });
</script>

<div class="page">
  <!-- Page header -->
  <div class="page-header">
    <div class="page-heading">
      <h2 class="page-title">Groups</h2>
      <p class="page-subtitle">Communities you're part of</p>
    </div>
    <button on:click={() => { showCreate = !showCreate; if (!showCreate) cancelCreate(); }} class="btn-new" class:cancel={showCreate}>
      {#if showCreate}
        <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
        Cancel
      {:else}
        <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
        New Group
      {/if}
    </button>
  </div>

  <!-- Create group form -->
  {#if showCreate}
    <div class="create-card">
      <div class="create-header">
        <div class="create-icon">
          <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
        </div>
        <div>
          <h3 class="create-title">New Group</h3>
          <p class="create-subtitle">Build a community around a topic</p>
        </div>
      </div>

      {#if createError}
        <p class="create-error">{createError}</p>
      {/if}

      <div class="field-wrap">
        <label class="field-label" for="group-name">Group Name</label>
        <input
          id="group-name"
          bind:value={newTitle}
          placeholder="e.g. Photography Club"
          class="field"
          on:keydown={(e) => e.key === 'Enter' && createGroup()}
        />
      </div>

      <div class="field-wrap">
        <label class="field-label" for="group-desc">Description <span class="optional">(optional)</span></label>
        <textarea
          id="group-desc"
          bind:value={newDescription}
          placeholder="What is this group about?"
          class="field textarea"
          rows="3"
        ></textarea>
      </div>

      <div class="create-footer">
        <button on:click={cancelCreate} class="btn-ghost-sm">Cancel</button>
        <button on:click={createGroup} class="btn-create" disabled={!newTitle.trim() || creating}>
          {#if creating}
            <span class="btn-spinner"></span> Creating…
          {:else}
            Create Group
          {/if}
        </button>
      </div>
    </div>
  {/if}

  <!-- Groups list -->
  <div class="groups-list">
    {#if loading}
      {#each [1, 2, 3] as _}
        <div class="group-card skeleton-card">
          <div class="sk-icon"></div>
          <div class="sk-body">
            <div class="sk-line short"></div>
            <div class="sk-line"></div>
          </div>
        </div>
      {/each}

    {:else if groups.length === 0}
      <div class="empty">
        <div class="empty-icon-wrap">
          <svg viewBox="0 0 24 24" width="32" height="32" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
        </div>
        <p class="empty-title">No groups yet</p>
        <p class="empty-sub">Create one or wait for an invite to get started.</p>
      </div>

    {:else}
      {#each groups as group}
        <div class="group-card" class:is-member={group.myRole === 'creator' || group.myRole === 'member'}>
          <div class="group-icon">
            {group.title.charAt(0).toUpperCase()}
          </div>

          <div class="group-info">
            <div class="group-title-row">
              <h3 class="group-title">{group.title}</h3>
              {#if group.myRole === "creator"}
                <span class="role-badge creator">Creator</span>
              {:else if group.myRole === "member"}
                <span class="role-badge member">Member</span>
              {:else if group.myRole === "invited"}
                <span class="role-badge invited">Invited</span>
              {/if}
            </div>
            {#if group.description}
              <p class="group-desc">{group.description}</p>
            {/if}
            <div class="group-meta">
              <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor" style="flex-shrink:0"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
              {group.memberCount} {group.memberCount === 1 ? "member" : "members"}
              <span class="meta-sep">·</span>
              by {group.creatorName}
            </div>
          </div>

          <div class="group-actions">
            {#if group.myRole === "creator" || group.myRole === "member"}
              <button on:click={() => openGroup(group.id)} class="btn-open">
                Open
                <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z"/></svg>
              </button>
            {:else if group.myRole === "pending"}
              <button on:click={() => respondInvite(group.id, "decline")} class="btn-pending">
                <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 15v-4H7l5-8v4h4l-5 8z"/></svg>
                Requested
              </button>
            {:else if group.myRole === "invited"}
              <button on:click={() => respondInvite(group.id, "accept")} class="btn-accept">Accept</button>
              <button on:click={() => respondInvite(group.id, "decline")} class="btn-decline">Decline</button>
            {:else}
              <button on:click={() => requestJoin(group.id)} class="btn-join">
                <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M15 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm-9-2V7H4v3H1v2h3v3h2v-3h3v-2H6zm9 4c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
                Join
              </button>
            {/if}
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .page {
    width: 100%;
    max-width: 680px;
    margin: 0 auto;
  }

  /* ─── Header ─── */
  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--border-subtle);
    gap: 12px;
  }

  .page-title {
    font-size: 1.5rem;
    font-weight: 800;
    color: var(--text);
    margin: 0 0 2px;
    letter-spacing: -0.02em;
  }

  .page-subtitle {
    font-size: 12px;
    color: var(--muted);
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .btn-new {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 9px 18px;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    transition: transform 0.2s, box-shadow 0.2s;
    white-space: nowrap;
    flex-shrink: 0;
  }

  .btn-new:hover {
    transform: translateY(-1px);
    box-shadow: 0 6px 20px var(--primary-glow);
  }

  .btn-new.cancel {
    background: var(--surface);
    color: var(--text-2);
    box-shadow: none;
    border: 1px solid var(--border);
  }

  .btn-new.cancel:hover {
    background: var(--danger-subtle);
    border-color: var(--danger);
    color: var(--danger);
    transform: none;
    box-shadow: none;
  }

  /* ─── Create form ─── */
  .create-card {
    background: var(--card-bg);
    border: 1px solid var(--primary-border);
    border-radius: var(--radius-md);
    padding: 20px;
    margin-bottom: 16px;
    display: flex;
    flex-direction: column;
    gap: 14px;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
    box-shadow: 0 0 0 4px var(--primary-subtle);
    animation: slide-down 0.2s ease;
  }

  @keyframes slide-down {
    from { opacity: 0; transform: translateY(-8px); }
    to   { opacity: 1; transform: translateY(0); }
  }

  .create-header {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .create-icon {
    width: 42px;
    height: 42px;
    border-radius: 10px;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .create-title {
    font-size: 1rem;
    font-weight: 700;
    color: var(--text);
    margin: 0 0 2px;
  }

  .create-subtitle {
    font-size: 12px;
    color: var(--muted);
    margin: 0;
  }

  .create-error {
    padding: 10px 14px;
    background: var(--danger-subtle);
    border: 1px solid var(--danger);
    color: var(--danger);
    border-radius: 8px;
    font-size: 13px;
    margin: 0;
  }

  .field-wrap {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .field-label {
    font-size: 11px;
    font-weight: 700;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .optional {
    font-weight: 400;
    color: var(--muted-2);
    text-transform: none;
    letter-spacing: 0;
  }

  .field {
    width: 100%;
    padding: 10px 14px;
    border: 1.5px solid var(--input-border);
    border-radius: var(--radius-sm);
    font-size: 14px;
    font-family: inherit;
    background: var(--input-bg);
    color: var(--text);
    transition: border-color 0.2s, box-shadow 0.2s;
    box-sizing: border-box;
  }

  .field::placeholder {
    color: var(--placeholder);
  }

  .field:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .textarea {
    resize: vertical;
    min-height: 80px;
    line-height: 1.6;
  }

  .create-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 4px;
    border-top: 1px solid var(--border-subtle);
  }

  .btn-ghost-sm {
    padding: 8px 16px;
    background: transparent;
    border: 1px solid var(--border);
    color: var(--muted);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.18s;
    width: auto;
  }

  .btn-ghost-sm:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .btn-create {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 22px;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    transition: transform 0.18s, box-shadow 0.18s;
    width: auto;
  }

  .btn-create:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 4px 16px var(--primary-glow);
  }

  .btn-create:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .btn-spinner {
    width: 10px;
    height: 10px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  @keyframes spin { to { transform: rotate(360deg); } }

  /* ─── Groups list ─── */
  .groups-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  /* ─── Group card ─── */
  .group-card {
    display: flex;
    align-items: center;
    gap: 14px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 16px 18px;
    transition: border-color 0.2s, box-shadow 0.2s, transform 0.2s;
    box-shadow: var(--card-shadow);
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .group-card:hover {
    border-color: var(--card-hover-border);
    box-shadow: var(--shadow-md);
    transform: translateY(-1px);
  }

  .group-card.is-member {
    border-left: 3px solid var(--primary);
  }

  .group-icon {
    width: 52px;
    height: 52px;
    border-radius: 14px;
    background: linear-gradient(135deg, var(--primary-subtle), var(--nav-active-bg));
    border: 1px solid var(--primary-border);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.45rem;
    font-weight: 800;
    flex-shrink: 0;
    letter-spacing: -0.02em;
  }

  .group-info {
    flex: 1;
    min-width: 0;
  }

  .group-title-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 2px;
  }

  .group-title {
    font-size: 15px;
    font-weight: 700;
    color: var(--text);
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .role-badge {
    font-size: 9px;
    font-weight: 700;
    padding: 2px 7px;
    border-radius: 999px;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    flex-shrink: 0;
  }

  .role-badge.creator {
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
  }

  .role-badge.member {
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .role-badge.invited {
    background: var(--warning-subtle);
    border: 1px solid var(--warning-border);
    color: var(--warning);
  }

  .group-desc {
    font-size: 12.5px;
    color: var(--muted);
    margin: 0 0 4px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .group-meta {
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 11px;
    color: var(--muted-2);
  }

  .meta-sep {
    color: var(--border-strong);
  }

  .group-actions {
    display: flex;
    gap: 6px;
    flex-shrink: 0;
    align-items: center;
  }

  /* ─── Action buttons ─── */
  .btn-open {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 7px 16px;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    transition: transform 0.18s, box-shadow 0.18s;
    width: auto;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .btn-open:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 14px var(--primary-glow);
  }

  .btn-join {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 16px;
    border: 1.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.18s, box-shadow 0.18s;
    width: auto;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .btn-join:hover {
    background: var(--nav-active-bg);
    box-shadow: 0 2px 10px var(--primary-glow);
  }

  .btn-accept {
    padding: 7px 14px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1.5px solid var(--primary-border);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.18s;
    width: auto;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .btn-accept:hover { background: var(--nav-active-bg); }

  .btn-decline {
    padding: 7px 14px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--muted);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.18s;
    width: auto;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .btn-decline:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .btn-pending {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    background: var(--warning-subtle);
    color: var(--warning);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    border: 1px solid var(--warning-border);
    cursor: pointer;
    transition: opacity 0.18s;
    width: auto;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .btn-pending:hover { opacity: 0.75; }

  /* ─── Skeleton ─── */
  .skeleton-card {
    pointer-events: none;
    box-shadow: none;
  }

  .sk-icon {
    width: 52px;
    height: 52px;
    border-radius: 14px;
    background: var(--border);
    flex-shrink: 0;
    animation: shimmer 1.4s ease infinite;
  }

  .sk-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 6px 0;
  }

  .sk-line {
    height: 11px;
    border-radius: 6px;
    background: var(--border);
    animation: shimmer 1.4s ease infinite;
    width: 100%;
  }

  .sk-line.short { width: 44%; }

  @keyframes shimmer {
    0%, 100% { opacity: 0.45; }
    50% { opacity: 0.9; }
  }

  /* ─── Empty state ─── */
  .empty {
    text-align: center;
    padding: 56px 24px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    backdrop-filter: blur(8px);
  }

  .empty-icon-wrap {
    color: var(--primary);
    opacity: 0.5;
    margin-bottom: 14px;
  }

  .empty-title {
    font-size: 16px;
    font-weight: 700;
    color: var(--text);
    margin: 0 0 6px;
  }

  .empty-sub {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  /* ─── Responsive ─── */
  @media (max-width: 560px) {
    .group-card {
      flex-wrap: wrap;
      padding: 14px;
    }

    .group-actions {
      width: 100%;
      justify-content: flex-end;
      padding-top: 10px;
      border-top: 1px solid var(--border-subtle);
    }

    .page-title { font-size: 1.25rem; }
  }
</style>
