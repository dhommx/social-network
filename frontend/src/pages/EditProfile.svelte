<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount } from "svelte";

  const dispatch = createEventDispatcher();

  let user = null;
  let formData = {
    firstName: '',
    lastName: '',
    nickname: '',
    about: '',
    dob: ''
  };
  let avatarFile = null;
  let isLoading = false;

  async function load() {
    try {
      user = await api("/me");
      formData = {
        firstName: user.firstName || '',
        lastName: user.lastName || '',
        nickname: user.nickname || '',
        about: user.about || '',
        dob: user.dob || ''
      };
    } catch {
      user = null;
    }
  }

  async function saveProfile() {
    isLoading = true;
    try {
      const data = new FormData();
      data.append('firstName', formData.firstName);
      data.append('lastName', formData.lastName);
      data.append('nickname', formData.nickname);
      data.append('about', formData.about);
      data.append('dob', formData.dob);

      if (avatarFile) {
        data.append('avatar', avatarFile);
      }

      await api("/update-profile", {
        method: "POST",
        body: data
      });

      await load();
      dispatch('profileUpdated');
      alert('Profile updated successfully!');
    } catch (e) {
      console.error("Failed to update profile:", e);
      alert('Failed to update profile: ' + e.message);
    } finally {
      isLoading = false;
    }
  }

  function handleAvatarChange(event) {
    const file = event.target.files[0];
    if (file) {
      avatarFile = file;
    }
  }

  function toProfile() {
    dispatch('toProfile');
  }

  onMount(load);
</script>

{#if user}
  <div class="edit-page">
    <div class="page-header">
      <h2>Edit Profile</h2>
      <p class="subtitle">Update your personal information</p>
    </div>

    <!-- Avatar Section -->
    <div class="avatar-card">
      <div class="avatar-preview">
        {#if user.avatar}
          <img src={"http://localhost:8080/" + user.avatar} alt="Avatar" class="avatar-img" />
        {:else}
          <div class="avatar-fallback">
            {user.firstName.charAt(0).toUpperCase()}
          </div>
        {/if}
      </div>
      <div class="avatar-info">
        <p class="avatar-label">Profile photo</p>
        <label class="btn-change-photo" for="avatar-input">
          {avatarFile ? avatarFile.name : "Change photo"}
        </label>
        <input id="avatar-input" type="file" accept="image/*" on:change={handleAvatarChange} style="display: none;" />
      </div>
    </div>

    <!-- Form -->
    <form on:submit|preventDefault={saveProfile} class="form-card">
      <div class="form-row">
        <div class="form-group">
          <label for="firstName">First Name</label>
          <input id="firstName" type="text" bind:value={formData.firstName} required class="field" />
        </div>
        <div class="form-group">
          <label for="lastName">Last Name</label>
          <input id="lastName" type="text" bind:value={formData.lastName} required class="field" />
        </div>
      </div>

      <div class="form-group">
        <label for="nickname">Nickname <span class="optional">(optional)</span></label>
        <input id="nickname" type="text" bind:value={formData.nickname} class="field" />
      </div>

      <div class="form-group">
        <label for="about">About <span class="optional">(optional)</span></label>
        <textarea id="about" bind:value={formData.about} rows="3" class="field"></textarea>
      </div>

      <div class="form-group">
        <label for="dob">Date of Birth</label>
        <input id="dob" type="date" bind:value={formData.dob} required class="field" />
      </div>

      <div class="form-actions">
        <button type="button" on:click={toProfile} class="btn-cancel">Cancel</button>
        <button type="submit" class="btn-save" disabled={isLoading}>
          {isLoading ? "Saving..." : "Save Changes"}
        </button>
      </div>
    </form>
  </div>
{:else}
  <p class="not-logged">Not logged in</p>
{/if}

<style>
  .edit-page {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .page-header {
    margin-bottom: 6px;
  }

  .page-header h2 {
    font-size: 2rem;
    color: #ecf6ff;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .subtitle {
    color: var(--muted);
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    margin: 2px 0 0;
  }

  .avatar-card,
  .form-card {
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-lg);
  }

  .avatar-card {
    display: flex;
    align-items: center;
    gap: 20px;
    padding: 18px;
  }

  .avatar-img {
    width: 78px;
    height: 78px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid rgba(32, 227, 210, 0.35);
    display: block;
  }

  .avatar-fallback {
    width: 78px;
    height: 78px;
    border-radius: 50%;
    border: 2px solid rgba(32, 227, 210, 0.35);
    background: rgba(32, 227, 210, 0.12);
    color: #b9fff8;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.8rem;
    font-weight: 700;
  }

  .avatar-label {
    font-size: 12px;
    font-weight: 600;
    color: #9ab7d2;
    margin: 0 0 8px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .btn-change-photo {
    display: inline-block;
    padding: 8px 14px;
    border: 1.5px solid rgba(32, 227, 210, 0.35);
    border-radius: 999px;
    color: var(--primary);
    background: rgba(32, 227, 210, 0.07);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: background 0.2s;
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-transform: uppercase;
  }

  .btn-change-photo:hover {
    background: rgba(32, 227, 210, 0.14);
  }

  .form-card {
    padding: 18px;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  .form-group {
    margin-bottom: 14px;
  }

  .form-group label {
    display: block;
    margin-bottom: 6px;
    font-size: 11px;
    font-weight: 700;
    color: #96b2ca;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .optional {
    font-weight: 400;
    color: #6f89a3;
    font-size: 11px;
  }

  .field {
    width: 100%;
    padding: 11px 12px;
    border: 1.5px solid #1f3750;
    border-radius: 9px;
    font-size: 14px;
    background: #0a121d;
    color: #e4f0ff;
    margin: 0;
    resize: vertical;
  }

  .field:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 8px;
    padding-top: 16px;
    border-top: 1px solid #1d3248;
  }

  .btn-cancel {
    padding: 9px 18px;
    border: 1px solid #2a4258;
    background: #0d1724;
    color: #a6bfd5;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .btn-cancel:hover {
    border-color: #3f5d78;
    color: #d5e9fb;
  }

  .btn-save {
    padding: 9px 20px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    transition: transform 0.2s, box-shadow 0.2s;
    width: auto;
  }

  .btn-save:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 0 16px var(--primary-glow);
  }

  .btn-save:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .not-logged {
    text-align: center;
    color: var(--muted);
  }

  @media (max-width: 600px) {
    .form-row {
      grid-template-columns: 1fr;
    }

    .avatar-card {
      flex-direction: column;
      align-items: flex-start;
      gap: 12px;
    }
  }
</style>
