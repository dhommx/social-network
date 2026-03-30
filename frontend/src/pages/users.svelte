<script>
  import { onMount, createEventDispatcher } from "svelte";
  import { api } from "../api";
  import Followbutton from "./followbutton.svelte";

  const dispatch = createEventDispatcher();

  let users = [];
  let isLoading = false;
  let loadError = "";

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
    <h2>Discover People</h2>
    <p class="subtitle">Find and follow people you know</p>
  </div>

  <div class="users-list">
    {#if isLoading}
      <div class="state-card">Loading users...</div>
    {/if}

    {#if loadError}
      <div class="error-card" role="alert">{loadError}</div>
    {/if}

    {#if !isLoading && !loadError}
    {#each users as u}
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
            <img src={`http://localhost:8080/${u.avatar}`} alt={u.firstName} />
          {:else}
            <div class="avatar-fallback">
              {u.firstName.charAt(0).toUpperCase()}
            </div>
          {/if}
        </div>
        <div class="user-info">
          <span class="user-name">{u.firstName} {u.lastName}</span>
          {#if u.nickname}
            <span class="user-handle">@{u.nickname}</span>
          {/if}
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

  .page-header h2 {
    font-size: 1.7rem;
    color: #ecf6ff;
    margin: 0 0 4px 0;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .subtitle {
    color: var(--muted);
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.09em;
    margin: 0;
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
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    padding: 14px 16px;
    margin-bottom: 10px;
    transition: border-color 0.2s;
    cursor: pointer;
  }

  .user-card:hover {
    border-color: #2b4f6b;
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
    border: 2px solid rgba(32, 227, 210, 0.35);
  }

  .avatar-fallback {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    border: 2px solid rgba(32, 227, 210, 0.35);
    background: rgba(32, 227, 210, 0.12);
    color: #b9fff8;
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
    color: #e6f2ff;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-handle {
    font-size: 13px;
    color: var(--muted);
  }

  .user-action {
    flex-shrink: 0;
  }

  .empty {
    text-align: center;
    padding: 60px 20px;
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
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
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
    border: 1px solid var(--border);
  }

  .error-card {
    color: #ffb5ba;
    background: rgba(255, 95, 103, 0.14);
    border: 1px solid rgba(255, 95, 103, 0.4);
  }

  .empty p {
    color: var(--muted);
    margin: 0;
    font-size: 15px;
  }
</style>
