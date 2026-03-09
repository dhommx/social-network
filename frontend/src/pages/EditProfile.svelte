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

      // Reload user data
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

<h2>Edit Profile</h2>

{#if user}
  <div class="edit-profile">
    <div class="avatar-section">
      {#if user.avatar}
        <div class="current-avatar">
          <img src={"http://localhost:8080/" + user.avatar} alt="Current Avatar" />
        </div>
      {/if}
      <div class="avatar-upload">
        <label for="avatar-input" class="upload-btn">Change Avatar</label>
        <input id="avatar-input" type="file" accept="image/*" on:change={handleAvatarChange} style="display: none;" />
        {#if avatarFile}
          <span class="file-name">{avatarFile.name}</span>
        {/if}
      </div>
    </div>

    <form on:submit|preventDefault={saveProfile} class="profile-form">
      <div class="form-group">
        <label for="firstName">First Name</label>
        <input id="firstName" type="text" bind:value={formData.firstName} required />
      </div>

      <div class="form-group">
        <label for="lastName">Last Name</label>
        <input id="lastName" type="text" bind:value={formData.lastName} required />
      </div>

      <div class="form-group">
        <label for="nickname">Nickname (optional)</label>
        <input id="nickname" type="text" bind:value={formData.nickname} />
      </div>

      <div class="form-group">
        <label for="about">About (optional)</label>
        <textarea id="about" bind:value={formData.about} rows="3"></textarea>
      </div>

      <div class="form-group">
        <label for="dob">Date of Birth</label>
        <input id="dob" type="date" bind:value={formData.dob} required />
      </div>

      <div class="actions">
        <button type="button" on:click={toProfile} class="btn secondary">Cancel</button>
        <button type="submit" class="btn primary" disabled={isLoading}>
          {#if isLoading}
            Saving...
          {:else}
            Save Changes
          {/if}
        </button>
      </div>
    </form>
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

  .edit-profile {
    max-width: 500px;
    margin: 0 auto;
  }

  .avatar-section {
    display: flex;
    align-items: center;
    gap: 20px;
    margin-bottom: 30px;
    padding: 20px;
    background: white;
    border-radius: 12px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  }

  .current-avatar img {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    object-fit: cover;
    border: 3px solid #667eea;
  }

  .upload-btn {
    display: inline-block;
    padding: 8px 16px;
    background: #667eea;
    color: white;
    border-radius: 6px;
    cursor: pointer;
    transition: background 0.3s ease;
  }

  .upload-btn:hover {
    background: #5a67d8;
  }

  .file-name {
    display: block;
    margin-top: 5px;
    font-size: 0.9rem;
    color: #6c757d;
  }

  .profile-form {
    background: white;
    padding: 30px;
    border-radius: 12px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-group label {
    display: block;
    margin-bottom: 5px;
    font-weight: 500;
    color: #333;
  }

  .form-group input,
  .form-group textarea {
    width: 100%;
    padding: 10px;
    border: 1px solid #ddd;
    border-radius: 6px;
    font-size: 16px;
    transition: border-color 0.3s ease;
  }

  .form-group input:focus,
  .form-group textarea:focus {
    outline: none;
    border-color: #667eea;
  }

  .actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
    margin-top: 30px;
  }

  .btn {
    padding: 12px 24px;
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

  .primary:hover:not(:disabled) {
    background: #5a67d8;
  }

  .primary:disabled {
    background: #ccc;
    cursor: not-allowed;
  }

  .secondary {
    background: #6c757d;
    color: white;
  }

  .secondary:hover {
    background: #5a6268;
  }

  .not-logged-in {
    text-align: center;
    color: #6c757d;
    font-size: 1.2rem;
  }
</style>