<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount } from "svelte";

  const dispatch = createEventDispatcher();

  let user = null;

  async function load() {
    try {
      user = await api("/me");
      console.log(user)
    } catch {
      user = null;
    }
  }


let stats = { followers: 0, following: 0 };

$: if (user) {
    (async () => {
      try {
        stats = await api("/follow-stats?id=" + user.id);
      } catch (e) {
        console.error("Failed to load follow stats:", e);
      }
    })();
  }

  async function logout() {
    await api("/logout");
    user = null;
    dispatch('logout');
  }

  function toFeed() {
    dispatch('toFeed');
  }

  onMount(load);
</script>

<h2>Profile</h2>

{#if user}
  <div class="profile">
    {#if user.avatar}
      <div class="avatar">
        <img src={"http://localhost:8080/" + user.avatar} alt="Avatar" />
      </div>
    {/if}

    <div class="info">
      <div class="info-item">
        <strong>Email:</strong> {user.email}
      </div>
      <div class="info-item">
        <strong>Name:</strong> {user.firstName} {user.lastName}
      </div>
      {#if user.nickname}
        <div class="info-item">
          <strong>Nickname:</strong> {user.nickname}
        </div>
      {/if}
      {#if user.about}
        <div class="info-item">
          <strong>About:</strong> {user.about}
        </div>
      {/if}
      <div class="info-item">
        <strong>Birthday:</strong> {user.dob}
      </div>
      <div class="info-item">
        <strong>Followers:</strong> {stats.followers}
        <strong> | Following:</strong> {stats.following}
        </div>
      
    </div>

    <div class="actions">
      <button on:click={toFeed} class="btn secondary">Feed</button>
      <button on:click={logout} class="btn danger">Logout</button>
    </div>
  </div>
{:else}
  <p class="not-logged-in">Not logged in</p>
{/if}

<style>
  h2 {
    margin-bottom: 30px;
    color: #333;
    font-size: 1.8rem;
  }

  .profile {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .avatar {
    margin-bottom: 20px;
  }

  .avatar img {
    width: 120px;
    height: 120px;
    border-radius: 50%;
    object-fit: cover;
    border: 4px solid #667eea;
  }

  .info {
    width: 100%;
    max-width: 400px;
    margin-bottom: 30px;
  }

  .info-item {
    margin-bottom: 15px;
    padding: 10px 15px;
    background: #f8f9fa;
    border-radius: 8px;
    border-left: 4px solid #667eea;
  }

  .actions {
    display: flex;
    gap: 10px;
  }

  .btn {
    padding: 10px 20px;
    border: none;
    border-radius: 8px;
    font-size: 16px;
    cursor: pointer;
    transition: all 0.3s ease;
  }

  .secondary {
    background: #6c757d;
    color: white;
  }

  .secondary:hover {
    background: #5a6268;
  }

  .danger {
    background: #dc3545;
    color: white;
  }

  .danger:hover {
    background: #c82333;
  }

  .not-logged-in {
    text-align: center;
    color: #6c757d;
    font-size: 1.2rem;
  }
</style>
