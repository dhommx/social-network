<script>
  import { api, fileUrl } from "../lib/api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";
  import { showAlert, showConfirm } from "../stores/dialogStore.js";
  import { groupsCreateOpen } from "../stores/groupsUiStore.js";

  const dispatch = createEventDispatcher();

  let groups = [];
  let loading = true;
  let creating = false;
  let ws = null;
  let destroyed = false;

  // Form fields
  let newTitle = "";
  let newDescription = "";
  let avatarFile = null;
  let avatarPreview = "";

  // Validation errors
  let errors = {};

  const MAX_AVATAR_SIZE = 5 * 1024 * 1024; // 5MB
  const ALLOWED_AVATAR_TYPES = ["image/jpeg", "image/png", "image/webp"];

  function validateAvatarImage(file) {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => {
        URL.revokeObjectURL(url);
        resolve();
      };
      img.onerror = () => {
        URL.revokeObjectURL(url);
        reject(new Error("Invalid image file."));
      };
      img.src = url;
    });
  }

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

  async function handleAvatarChange(e) {
    const input = /** @type {HTMLInputElement} */ (e.target);
    const file = input.files?.[0];
    input.value = "";
    errors = { ...errors, avatar: "" };
    if (!file) return;
    if (!ALLOWED_AVATAR_TYPES.includes(file.type)) {
      errors = { ...errors, avatar: "Avatar must be JPG, PNG, or WebP." };
      return;
    }
    if (file.size > MAX_AVATAR_SIZE) {
      errors = { ...errors, avatar: "Avatar must be 5MB or less." };
      return;
    }
    try {
      await validateAvatarImage(file);
    } catch (err) {
      errors = { ...errors, avatar: err.message || "Invalid image file." };
      return;
    }
    if (avatarPreview) URL.revokeObjectURL(avatarPreview);
    avatarFile = file;
    avatarPreview = URL.createObjectURL(file);
  }

  function removeAvatar() {
    if (avatarPreview) URL.revokeObjectURL(avatarPreview);
    avatarFile = null;
    avatarPreview = "";
    errors = { ...errors, avatar: "" };
  }

  function validateForm() {
    const e = {};
    if (!newTitle.trim()) {
      e.title = "Group name is required.";
    } else if (newTitle.trim().length < 3) {
      e.title = "Name must be at least 3 characters.";
    } else if (newTitle.trim().length > 100) {
      e.title = "Name cannot exceed 100 characters.";
    }
    if (newDescription.length > 500) {
      e.description = "Description cannot exceed 500 characters.";
    }
    errors = e;
    return Object.keys(e).length === 0;
  }

  async function createGroup() {
    if (creating) return;
    if (!validateForm()) return;
    creating = true;
    try {
      const form = new FormData();
      form.append("title", newTitle.trim());
      form.append("description", newDescription.trim());
      if (avatarFile) form.append("avatar", avatarFile);

      await api("/groups", { method: "POST", body: form });
      cancelCreate();
      loadGroups();
    } catch (e) {
      errors = { ...errors, form: e.message || "Could not create group." };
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

  async function deleteGroup(group) {
    const confirmed = await showConfirm(
      `Delete "${group.title}"? This will permanently remove the group, members, posts, messages, and events.`,
      () => {},
      () => {},
      "Delete Group",
      {
        confirmText: "Delete",
        cancelText: "Cancel",
        confirmVariant: "danger",
        contextName: group.title,
        contextAvatar: group.avatar ? fileUrl(group.avatar) : "",
      }
    );
    if (!confirmed) return;

    try {
      await api("/groups", {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId: group.id }),
      });
      loadGroups();
    } catch (e) {
      showAlert(e.message || "Could not delete group.");
    }
  }

  function openGroup(groupId) {
    dispatch("openGroup", groupId);
  }

  function cancelCreate() {
    $groupsCreateOpen = false;
    newTitle = "";
    newDescription = "";
    if (avatarPreview) URL.revokeObjectURL(avatarPreview);
    avatarFile = null;
    avatarPreview = "";
    errors = {};
  }

  // Categorize groups reactively
  $: yourGroups = groups.filter(g => g.myRole === "creator" || g.myRole === "member");
  $: pendingGroups = groups.filter(g => g.myRole === "pending" || g.myRole === "invited");
  $: otherGroups = groups.filter(g => !g.myRole);
  $: popularGroups = [...otherGroups].sort((a, b) => b.memberCount - a.memberCount).slice(0, 6);
  $: popularIds = new Set(popularGroups.map(g => g.id));
  $: discoveryGroups = [
    ...popularGroups,
    ...otherGroups
      .filter(g => !popularIds.has(g.id))
      .sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()),
  ];

  onMount(() => {
    loadGroups();
    connectWS();
  });

  onDestroy(() => {
    destroyed = true;
    if (ws) { ws.onclose = null; ws.close(); }
    if (avatarPreview) URL.revokeObjectURL(avatarPreview);
  });
</script>

<div class="page">
  <!-- Create group form -->
  {#if $groupsCreateOpen}
    <div class="create-card">
      <div class="create-preview">
        <div class="preview-avatar-wrap">
          <div class="preview-avatar">
            {#if avatarPreview}
              <img src={avatarPreview} alt="Preview" />
            {:else}
              <span>{newTitle ? newTitle.charAt(0).toUpperCase() : "?"}</span>
            {/if}
          </div>
        </div>
        <div class="preview-name">{newTitle || "Group Name"}</div>
      </div>

      <div class="create-fields">
        <div class="create-header-info">
          <div class="create-icon">
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
          </div>
          <div>
            <h3 class="create-title">Create a Group</h3>
            <p class="create-subtitle">Build a community around a topic</p>
          </div>
        </div>

        {#if errors.form}
          <p class="error-banner">{errors.form}</p>
        {/if}

        <!-- Name -->
        <div class="field-wrap">
          <label class="field-label" for="group-name">
            Group Name <span class="required-mark">*</span>
          </label>
          <input
            id="group-name"
            bind:value={newTitle}
            placeholder="e.g. Photography Club"
            class="field"
            class:field-error={errors.title}
            maxlength="100"
            on:keydown={(e) => e.key === 'Enter' && createGroup()}
          />
          {#if errors.title}<p class="field-err">{errors.title}</p>{/if}
          <span class="field-hint">{newTitle.length}/100</span>
        </div>

        <!-- Description -->
        <div class="field-wrap">
          <label class="field-label" for="group-desc">
            Description <span class="optional">(optional)</span>
          </label>
          <textarea
            id="group-desc"
            bind:value={newDescription}
            placeholder="What is this group about?"
            class="field textarea"
            class:field-error={errors.description}
            rows="3"
            maxlength="500"
          ></textarea>
          {#if errors.description}<p class="field-err">{errors.description}</p>{/if}
          <span class="field-hint">{newDescription.length}/500</span>
        </div>

        <!-- Avatar upload -->
        <div class="field-wrap">
          <span class="field-label">Group Avatar</span>
          {#if errors.avatar}<p class="field-err">{errors.avatar}</p>{/if}
          <div class="avatar-upload-row">
            {#if avatarPreview}
              <div class="avatar-preview">
                <img src={avatarPreview} alt="Avatar preview" />
                <button type="button" class="remove-avatar" on:click={removeAvatar} title="Remove avatar">
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
                </button>
              </div>
            {/if}
            <label class="avatar-upload-btn" for="group-avatar">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/></svg>
              {avatarFile ? "Change Image" : "Upload Image"}
            </label>
            <input
              id="group-avatar"
              type="file"
              accept="image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp"
              style="display:none"
              on:change={handleAvatarChange}
            />
            <span class="field-hint">JPG, PNG, or WebP · max 5MB</span>
          </div>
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
    </div>
  {/if}

  <!-- Loading state -->
  {#if loading}
    <div class="groups-grid">
      {#each [1, 2, 3, 4, 5, 6] as _}
        <div class="group-card skeleton-card">
          <div class="sk-avatar-wrap"><div class="sk-avatar"></div></div>
          <div class="sk-body">
            <div class="sk-line short"></div>
            <div class="sk-line"></div>
            <div class="sk-line mid"></div>
          </div>
        </div>
      {/each}
    </div>

  {:else if groups.length === 0}
    <div class="empty">
      <div class="empty-icon-wrap">
        <svg viewBox="0 0 24 24" width="40" height="40" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
      </div>
      <p class="empty-title">No groups yet</p>
      <p class="empty-sub">Create the first group or wait for an invite.</p>
    </div>

  {:else}
    <!-- Your Groups -->
    {#if yourGroups.length > 0}
      <section class="category-section">
        <div class="category-header">
          <h3 class="category-title">Your Groups</h3>
          <span class="category-count">{yourGroups.length}</span>
        </div>
        <div class="groups-grid">
          {#each yourGroups as group}
            <div class="group-card is-member" on:click={() => openGroup(group.id)} role="button" tabindex="0" on:keydown={(e) => e.key === 'Enter' && openGroup(group.id)}>
              <div class="card-avatar-wrap">
                <div class="card-avatar">
                  {#if group.avatar}
                    <img src={fileUrl(group.avatar)} alt={group.title} />
                  {:else}
                    <span>{group.title.charAt(0).toUpperCase()}</span>
                  {/if}
                </div>
                {#if group.myRole === "creator"}
                  <span class="role-pip creator" title="Creator">👑</span>
                {:else}
                  <span class="role-pip member" title="Member"></span>
                {/if}
              </div>
              <div class="card-body">
                <div class="card-title-row">
                  <h3 class="card-name">{group.title}</h3>
                  {#if group.myRole === "creator"}
                    <span class="role-badge creator">Creator</span>
                  {:else}
                    <span class="role-badge member">Member</span>
                  {/if}
                </div>
                {#if group.description}
                  <p class="card-desc">{group.description}</p>
                {/if}
                <div class="card-meta">
                  <svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
                  {group.memberCount} {group.memberCount === 1 ? "member" : "members"}
                  <span class="meta-dot">·</span>
                  by {group.creatorName}
                </div>
                <div class="card-action">
                  <button
                    class="btn-open"
                    on:click|stopPropagation={() => openGroup(group.id)}
                  >
                    Open
                    <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z"/></svg>
                  </button>
                  {#if group.myRole === "creator"}
                    <button
                      class="btn-delete"
                      on:click|stopPropagation={() => deleteGroup(group)}
                    >
                      Delete
                    </button>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      </section>
    {/if}

    <!-- Pending & Invited -->
    {#if pendingGroups.length > 0}
      <section class="category-section">
        <div class="category-header">
          <h3 class="category-title">Pending &amp; Invited</h3>
          <span class="category-count">{pendingGroups.length}</span>
        </div>
        <div class="groups-grid">
          {#each pendingGroups as group}
            <div class="group-card is-pending">
              <div class="card-avatar-wrap">
                <div class="card-avatar">
                  {#if group.avatar}
                    <img src={fileUrl(group.avatar)} alt={group.title} />
                  {:else}
                    <span>{group.title.charAt(0).toUpperCase()}</span>
                  {/if}
                </div>
              </div>
              <div class="card-body">
                <div class="card-title-row">
                  <h3 class="card-name">{group.title}</h3>
                  {#if group.myRole === "invited"}
                    <span class="role-badge invited">Invited</span>
                  {:else}
                    <span class="role-badge pending">Requested</span>
                  {/if}
                </div>
                {#if group.description}
                  <p class="card-desc">{group.description}</p>
                {/if}
                <div class="card-meta">
                  <svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
                  {group.memberCount} {group.memberCount === 1 ? "member" : "members"}
                  <span class="meta-dot">·</span>
                  by {group.creatorName}
                </div>
                <div class="card-action">
                  {#if group.myRole === "invited"}
                    <button on:click|stopPropagation={() => respondInvite(group.id, "accept")} class="btn-accept">Accept</button>
                    <button on:click|stopPropagation={() => respondInvite(group.id, "decline")} class="btn-decline">Decline</button>
                  {:else}
                    <button on:click|stopPropagation={() => respondInvite(group.id, "decline")} class="btn-pending-cancel">
                      <svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 15v-4H7l5-8v4h4l-5 8z"/></svg>
                      Requested
                    </button>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      </section>
    {/if}

    <!-- Discovery Groups (popular first, then newest) -->
    {#if discoveryGroups.length > 0}
      <section class="category-section">
        <div class="category-header">
          <h3 class="category-title">Discover Groups</h3>
          <span class="category-count">{discoveryGroups.length}</span>
        </div>
        <div class="groups-grid">
          {#each discoveryGroups as group}
            <div class="group-card">
              <div class="card-avatar-wrap">
                <div class="card-avatar">
                  {#if group.avatar}
                    <img src={fileUrl(group.avatar)} alt={group.title} />
                  {:else}
                    <span>{group.title.charAt(0).toUpperCase()}</span>
                  {/if}
                </div>
              </div>
              <div class="card-body">
                <h3 class="card-name">{group.title}</h3>
                {#if group.description}
                  <p class="card-desc">{group.description}</p>
                {/if}
                <div class="card-meta">
                  <svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
                  {group.memberCount} {group.memberCount === 1 ? "member" : "members"}
                  <span class="meta-dot">·</span>
                  by {group.creatorName}
                </div>
                <div class="card-action">
                  <button on:click={() => requestJoin(group.id)} class="btn-join">
                    <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M15 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm-9-2V7H4v3H1v2h3v3h2v-3h3v-2H6zm9 4c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
                    Join
                  </button>
                </div>
              </div>
            </div>
          {/each}
        </div>
      </section>
    {/if}
  {/if}
</div>

<style>
  .page {
    width: min(100%, 1060px);
    margin: 0 auto;
  }

  /* ─── Create form ─── */
  .create-card {
    display: grid;
    grid-template-columns: 220px 1fr;
    gap: 0;
    background: var(--card-bg);
    border: 1px solid var(--primary-border);
    border-radius: var(--radius-md);
    margin-bottom: 28px;
    overflow: hidden;
    box-shadow: 0 0 0 4px var(--primary-subtle), var(--card-shadow);
    animation: slide-down 0.2s ease;
  }

  @keyframes slide-down {
    from { opacity: 0; transform: translateY(-10px); }
    to   { opacity: 1; transform: translateY(0); }
  }

  /* Live preview panel */
  .create-preview {
    background: var(--surface);
    border-right: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 16px 12px;
  }

  .preview-avatar-wrap {
    padding: 0 0 10px;
  }

  .preview-avatar {
    width: 56px;
    height: 56px;
    border-radius: 50%;
    border: 3px solid var(--surface);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.4rem;
    font-weight: 800;
    overflow: hidden;
    box-shadow: 0 2px 8px rgba(0,0,0,0.25);
  }

  .preview-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .preview-name {
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
    text-align: center;
    padding: 0 12px 16px;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Fields panel */
  .create-fields {
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .create-header-info {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 4px;
  }

  .create-icon {
    width: 40px;
    height: 40px;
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

  .error-banner {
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
    gap: 5px;
  }

  .field-label {
    font-size: 11px;
    font-weight: 700;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .required-mark {
    color: var(--danger);
    font-weight: 900;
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

  .field::placeholder { color: var(--placeholder); }

  .field:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .field.field-error {
    border-color: var(--danger);
  }

  .textarea {
    resize: vertical;
    min-height: 80px;
    line-height: 1.6;
  }

  .field-err {
    font-size: 11px;
    color: var(--danger);
    margin: 0;
  }

  .field-hint {
    font-size: 10px;
    color: var(--muted-2);
    align-self: flex-end;
  }

  /* Avatar upload */
  .avatar-upload-row {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }

  .avatar-preview {
    position: relative;
    width: 52px;
    height: 52px;
    border-radius: 50%;
    overflow: visible;
    flex-shrink: 0;
  }

  .avatar-preview img {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--primary-border);
    display: block;
  }

  .remove-avatar {
    position: absolute;
    top: -4px;
    right: -4px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--danger);
    color: #fff;
    border: none;
    font-size: 9px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    transition: opacity 0.2s;
  }

  .remove-avatar:hover { opacity: 0.8; }

  .avatar-upload-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 16px;
    border: 1.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.18s;
    white-space: nowrap;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .avatar-upload-btn:hover { background: var(--nav-active-bg); }

  .create-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding-top: 8px;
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

  .btn-create:disabled { opacity: 0.5; cursor: not-allowed; }

  .btn-spinner {
    width: 10px;
    height: 10px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  @keyframes spin { to { transform: rotate(360deg); } }

  /* ─── Category sections ─── */
  .category-section {
    margin-bottom: 32px;
  }

  .category-header {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 14px;
  }

  .category-title {
    font-size: 11px;
    font-weight: 800;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    margin: 0;
  }

  .category-count {
    font-size: 10px;
    font-weight: 700;
    color: var(--muted-2);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 999px;
    padding: 1px 7px;
  }

  /* ─── Grid ─── */
  .groups-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 14px;
  }

  /* ─── Group Card ─── */
  .group-card {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    overflow: hidden;
    box-shadow: var(--card-shadow);
    display: flex;
    flex-direction: column;
    transition: transform 0.22s ease, box-shadow 0.22s ease, border-color 0.22s ease;
    cursor: default;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .group-card:hover {
    transform: translateY(-3px);
    box-shadow: var(--shadow-md), 0 0 0 1px var(--primary-border);
    border-color: var(--card-hover-border);
  }

  .group-card.is-member {
    cursor: pointer;
    border-color: var(--primary-border);
  }

  .group-card.is-member:hover {
    box-shadow: var(--shadow-md), 0 0 16px var(--primary-glow);
  }

  .group-card.is-pending {
    border-left: 3px solid var(--warning, #FAA61A);
  }

  /* Card avatar */
  .card-avatar-wrap {
    position: relative;
    padding: 0 16px;
    margin-top: 14px;
    margin-bottom: 6px;
    display: flex;
    align-items: flex-end;
  }

  .card-avatar {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    border: 3px solid var(--card-bg);
    background: linear-gradient(135deg, var(--primary-subtle), var(--nav-active-bg));
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.4rem;
    font-weight: 800;
    overflow: hidden;
    box-shadow: 0 2px 8px rgba(0,0,0,0.2);
    flex-shrink: 0;
    letter-spacing: -0.02em;
  }

  .card-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .role-pip {
    position: absolute;
    bottom: 2px;
    left: 50px;
    font-size: 12px;
    line-height: 1;
  }

  .role-pip.member {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: var(--primary);
    border: 2px solid var(--card-bg);
  }

  /* Card body */
  .card-body {
    padding: 6px 16px 16px;
    display: flex;
    flex-direction: column;
    gap: 5px;
    flex: 1;
  }

  .card-title-row {
    display: flex;
    align-items: center;
    gap: 7px;
    flex-wrap: wrap;
    margin-bottom: 1px;
  }

  .card-name {
    font-size: 14px;
    font-weight: 800;
    color: var(--text);
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: 1;
    min-width: 0;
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
    background: var(--warning-subtle, rgba(250,166,26,0.15));
    border: 1px solid var(--warning-border, rgba(250,166,26,0.4));
    color: var(--warning, #FAA61A);
  }

  .role-badge.pending {
    background: var(--warning-subtle, rgba(250,166,26,0.15));
    border: 1px solid var(--warning-border, rgba(250,166,26,0.4));
    color: var(--warning, #FAA61A);
  }

  .card-desc {
    font-size: 12px;
    color: var(--muted);
    margin: 0;
    line-height: 1.45;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .card-meta {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 11px;
    color: var(--muted-2);
    margin-top: 2px;
  }

  .meta-dot { color: var(--border-strong); }

  /* Push action to bottom */
  .card-action {
    margin-top: auto;
    padding-top: 10px;
    display: flex;
    gap: 6px;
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
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    transition: transform 0.18s, box-shadow 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-open:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 14px var(--primary-glow);
  }

  .btn-delete {
    padding: 7px 14px;
    border: 1px solid var(--danger);
    background: var(--danger-subtle);
    color: var(--danger);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    transition: opacity 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-delete:hover {
    opacity: 0.8;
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
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.18s, box-shadow 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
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
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-accept:hover { background: var(--nav-active-bg); }

  .btn-decline {
    padding: 7px 14px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--muted);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-decline:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .btn-pending-cancel {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    background: var(--warning-subtle, rgba(250,166,26,0.15));
    color: var(--warning, #FAA61A);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    border: 1px solid var(--warning-border, rgba(250,166,26,0.4));
    cursor: pointer;
    transition: opacity 0.18s;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-pending-cancel:hover { opacity: 0.75; }

  /* ─── Skeleton ─── */
  .skeleton-card { pointer-events: none; }

  .sk-avatar-wrap {
    padding: 0 16px;
    margin-top: 14px;
    margin-bottom: 8px;
  }

  .sk-avatar {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    background: var(--border);
    border: 3px solid var(--card-bg);
    animation: shimmer 1.4s ease infinite;
  }

  .sk-body {
    padding: 6px 16px 16px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .sk-line {
    height: 10px;
    border-radius: 6px;
    background: var(--border);
    animation: shimmer 1.4s ease infinite;
    width: 100%;
  }

  .sk-line.short { width: 50%; }
  .sk-line.mid { width: 70%; }

  @keyframes shimmer {
    0%, 100% { opacity: 0.45; }
    50% { opacity: 0.9; }
  }

  /* ─── Empty state ─── */
  .empty {
    text-align: center;
    padding: 64px 24px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    backdrop-filter: blur(8px);
  }

  .empty-icon-wrap {
    color: var(--primary);
    opacity: 0.45;
    margin-bottom: 16px;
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
  @media (max-width: 860px) {
    .groups-grid { grid-template-columns: repeat(2, 1fr); }
  }

  @media (max-width: 620px) {
    .page { max-width: 100%; }
    .groups-grid { grid-template-columns: 1fr; }
    .create-card { grid-template-columns: 1fr; }
    .create-preview {
      flex-direction: row;
      align-items: center;
      padding: 14px 16px;
      border-right: none;
      border-bottom: 1px solid var(--border-subtle);
      gap: 14px;
    }
    .preview-avatar-wrap { margin-top: 0; padding: 0; }
    .preview-name { padding: 0; font-size: 15px; }
  }
</style>
