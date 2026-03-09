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

  async function updatePrivacy(isPrivate) {
    try {
      await api("/update-privacy", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ isPrivate })
      });
      user.isPrivate = isPrivate;
    } catch (e) {
      console.error("Failed to update privacy:", e);
    }
  }

  function editProfile() {
    dispatch('toEditProfile');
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
      <div class="info-card">
        <h3>Personal Information</h3>
        <div class="info-row">
          <span class="label">Email:</span>
          <span class="value">{user.email}</span>
        </div>
        <div class="info-row">
          <span class="label">Name:</span>
          <span class="value">{user.firstName} {user.lastName}</span>
        </div>
        {#if user.nickname}
          <div class="info-row">
            <span class="label">Nickname:</span>
            <span class="value">{user.nickname}</span>
          </div>
        {/if}
        {#if user.about}
          <div class="info-row">
            <span class="label">About:</span>
            <span class="value">{user.about}</span>
          </div>
        {/if}
        <div class="info-row">
          <span class="label">Birthday:</span>
          <span class="value">{user.dob}</span>
        </div>
      </div>

      <div class="stats-card">
        <h3>Statistics</h3>
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">{stats.followers}</div>
            <div class="stat-label">Followers</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{stats.following}</div>
            <div class="stat-label">Following</div>
          </div>
        </div>
      </div>

      <div class="privacy-card">
        <h3>Privacy Settings</h3>
        <div class="privacy-options">
          <label class="privacy-option {user.isPrivate ? '' : 'active'}">
            <input type="radio" bind:group={user.isPrivate} value={false} on:change={(e) => updatePrivacy(false)} />
            Public
          </label>
          <label class="privacy-option {user.isPrivate ? 'active' : ''}">
            <input type="radio" bind:group={user.isPrivate} value={true} on:change={(e) => updatePrivacy(true)} />
            Private
          </label>
        </div>
      </div>
    </div>

    <div class="actions">
      <button on:click={editProfile} class="btn primary">Edit Profile</button>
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
    max-width: 600px;
    display: grid;
    grid-template-columns: 1fr;
    gap: 20px;
  }

  .info-card, .stats-card, .privacy-card {
    background: white;
    border-radius: 12px;
    padding: 20px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    border: 1px solid #e9ecef;
  }

  .info-card h3, .stats-card h3, .privacy-card h3 {
    margin: 0 0 15px 0;
    color: #333;
    font-size: 1.2rem;
    font-weight: 600;
  }

  .info-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 0;
    border-bottom: 1px solid #f8f9fa;
  }

  .info-row:last-child {
    border-bottom: none;
  }

  .label {
    font-weight: 500;
    color: #6c757d;
  }

  .value {
    font-weight: 500;
    color: #333;
  }

  .stats-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
  }

  .stat-item {
    text-align: center;
    padding: 15px;
    background: #f8f9fa;
    border-radius: 8px;
  }

  .stat-number {
    font-size: 2rem;
    font-weight: bold;
    color: #667eea;
    margin-bottom: 5px;
  }

  .stat-label {
    font-size: 0.9rem;
    color: #6c757d;
    font-weight: 500;
  }

  .privacy-options {
    display: flex;
    gap: 10px;
  }

  .privacy-option {
    position: relative;
    padding: 10px 20px;
    background: #e9ecef;
    border-radius: 25px;
    cursor: pointer;
    transition: all 0.3s ease;
    color: #6c757d;
    font-weight: 500;
    flex: 1;
    text-align: center;
  }

  .privacy-option.active {
    background: #667eea;
    color: white;
    box-shadow: 0 2px 5px rgba(102, 126, 234, 0.3);
  }

  .privacy-option input[type="radio"] {
    position: absolute;
    opacity: 0;
    pointer-events: none;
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

  .primary {
    background: #667eea;
    color: white;
  }

  .primary:hover {
    background: #5a67d8;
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
