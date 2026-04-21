<script>
  import { onMount, createEventDispatcher } from "svelte";
  import { api, fileUrl } from "../api";
  import Followbutton from "./followbutton.svelte";

  const dispatch = createEventDispatcher();

  let users = [];
  let searchQuery = "";
  let isLoading = false;
  let loadError = "";

  $: normalizedQuery = searchQuery.trim().toLowerCase();
  $: filteredUsers = normalizedQuery
    ? users.filter((u) => {
        const fullName = `${u.firstName || ""} ${u.lastName || ""}`.toLowerCase();
        const username = (u.nickname || "").toLowerCase();
        return fullName.includes(normalizedQuery) || username.includes(normalizedQuery);
      })
    : users;

  async function load() {
    isLoading = true;
    loadError = "";
    try {
      users = await api("/users");
    } catch (e) {
      if (e.message && e.message.toLowerCase().includes("unauthorized")) {
        dispatch("logout");
      } else {
        console.error("failed to load users", e);
        loadError = "Unable to load users right now. Please try again.";
      }
    } finally {
      isLoading = false;
    }
  }

  function handleViewProfile(userId) {
    dispatch("viewProfile", userId);
  }

  function onCardKeydown(event, userId) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      handleViewProfile(userId);
    }
  }

  onMount(load);
</script>

<div class="page">
  <div class="page-header">
    <div class="search-wrap">
      <input
        class="search-input"
        type="text"
        bind:value={searchQuery}
        placeholder="Search by name or username"
        aria-label="Search users"
      />
    </div>
    <div class="search-divider" aria-hidden="true"></div>
  </div>

  <div class="users-list">
    {#if isLoading}
      <div class="state-card">Loading users...</div>
    {/if}

    {#if loadError}
      <div class="error-card" role="alert">{loadError}</div>
    {/if}

    {#if !isLoading && !loadError}
    {#each filteredUsers as u}
      <div
        class="user-card"
        role="button"
        tabindex="0"
        aria-label={`Open profile of ${u.firstName} ${u.lastName}`}
        on:click={() => handleViewProfile(u.id)}
        on:keydown={(event) => onCardKeydown(event, u.id)}
      >
        <div class="user-avatar">
          {#if u.avatar}
            <img src={fileUrl(u.avatar)} alt={u.firstName} />
          {:else}
            <div class="avatar-fallback">
              {u.firstName.charAt(0).toUpperCase()}
            </div>
          {/if}
        </div>
        <div class="user-info">
          <span class="user-name">{u.firstName} {u.lastName}</span>
          <span class="user-username">Username: {u.nickname ? `@${u.nickname}` : "Not set"}</span>
        </div>
        <div class="user-action" role="presentation" on:click|stopPropagation>
          <Followbutton targetId={u.id} />
        </div>
      </div>
    {/each}

    {#if users.length === 0}
      <div class="empty">
        <p>No users found.</p>
      </div>
    {:else if filteredUsers.length === 0}
      <div class="empty">
        <p>No users match your search.</p>
      </div>
    {/if}
    {/if}
  </div>
</div>

<style>
  .page {
    width: 100%;
  }

  .page-header {
    margin-bottom: 20px;
  }

  .search-wrap {
    margin-top: 0;
  }

  .search-input {
    width: 100%;
    max-width: 420px;
    border: 1px solid var(--border);
    background: var(--glass-bg);
    color: var(--text);
    border-radius: 999px;
    padding: 10px 14px;
    font-size: 14px;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .search-divider {
    margin-top: 12px;
    border-bottom: 1px solid var(--border);
  }

  .users-list {
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .user-card {
    display: flex;
    align-items: center;
    gap: 12px;
    background: var(--glass-bg);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    padding: 14px 16px;
    margin-bottom: 10px;
    transition: border-color 0.2s;
    cursor: pointer;
  }

  .user-card:hover {
    border-color: var(--primary-border);
  }

  .user-card:focus-visible {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .user-avatar {
    flex-shrink: 0;
  }

  .user-avatar img {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    display: block;
    border: 2px solid var(--primary-border);
  }

  .avatar-fallback {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    border: 2px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.2rem;
    font-weight: 700;
  }

  .user-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .user-name {
    font-weight: 700;
    font-size: 15px;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-username {
    font-size: 13px;
    color: var(--muted);
  }

  .user-action {
    flex-shrink: 0;
  }

  .empty {
    text-align: center;
    padding: 60px 20px;
    background: var(--glass-bg);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
  }

  .state-card,
  .error-card {
    text-align: center;
    padding: 20px;
    border-radius: var(--radius-md);
    margin-bottom: 10px;
    font-size: 14px;
  }

  .state-card {
    color: var(--muted);
    background: var(--glass-bg);
    border: 1px solid var(--border);
  }

  .error-card {
    color: var(--danger);
    background: var(--danger-subtle);
    border: 1px solid var(--danger);
  }

  .empty p {
    color: var(--muted);
    margin: 0;
    font-size: 15px;
  }
</style>
