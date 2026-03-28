<script>
  import { onMount, createEventDispatcher } from "svelte";
  import { api } from "../api";
  import Followbutton from "./followbutton.svelte";

  const dispatch = createEventDispatcher();

  let users = [];

  async function load() {
    try {
      users = await api("/users");
    } catch (e) {
      if (e.message && e.message.toLowerCase().includes("unauthorized")) {
        dispatch("logout");
      } else {
        console.error("failed to load users", e);
      }
    }
  }

  function handleViewProfile(userId) {
    dispatch("viewProfile", userId);
  }

  onMount(load);
</script>

<div class="page">
  <div class="page-header">
    <h2>Discover People</h2>
    <p class="subtitle">Find and follow people you know</p>
  </div>

  <div class="users-list">
    {#each users as u}
      <div class="user-card" on:click={() => handleViewProfile(u.id)}>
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
        <div class="user-action" on:click|stopPropagation>
          <Followbutton targetId={u.id} />
        </div>
      </div>
    {/each}

    {#if users.length === 0}
      <div class="empty">
        <p>No users found.</p>
      </div>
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
    font-size: 1.4rem;
    font-weight: 800;
    color: #0f1419;
    margin: 0 0 4px 0;
  }

  .subtitle {
    color: #536471;
    font-size: 14px;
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
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 14px 16px;
    margin-bottom: 10px;
    transition: box-shadow 0.15s;
    cursor: pointer;
  }

  .user-card:hover {
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.06);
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
    border: 2px solid #e7ecf0;
  }

  .avatar-fallback {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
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
    color: #0f1419;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-handle {
    font-size: 13px;
    color: #536471;
  }

  .user-action {
    flex-shrink: 0;
  }

  .empty {
    text-align: center;
    padding: 60px 20px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
  }

  .empty p {
    color: #536471;
    margin: 0;
    font-size: 15px;
  }
</style>
