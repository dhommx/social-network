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
  .edit-page { width: 100%; }

  .page-header { margin-bottom: 20px; }

  .page-header h2 {
    font-size: 1.4rem;
    font-weight: 800;
    color: #0f1419;
    margin: 0 0 4px 0;
  }

  .subtitle { color: #536471; font-size: 14px; margin: 0; }

  /* ---- Avatar Card ---- */
  .avatar-card {
    display: flex;
    align-items: center;
    gap: 20px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 20px;
    margin-bottom: 12px;
  }

  .avatar-img {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    object-fit: cover;
    border: 3px solid #e7ecf0;
    display: block;
  }

  .avatar-fallback {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.8rem;
    font-weight: 700;
  }

  .avatar-label {
    font-size: 14px;
    font-weight: 600;
    color: #0f1419;
    margin: 0 0 8px 0;
  }

  .btn-change-photo {
    display: inline-block;
    padding: 7px 18px;
    border: 1.5px solid #1d9bf0;
    border-radius: 999px;
    color: #1d9bf0;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    max-width: 200px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .btn-change-photo:hover { background: #e8f5fd; }

  /* ---- Form Card ---- */
  .form-card {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 20px;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  .form-group {
    margin-bottom: 16px;
  }

  .form-group label {
    display: block;
    margin-bottom: 6px;
    font-size: 14px;
    font-weight: 600;
    color: #0f1419;
  }

  .optional {
    font-weight: 400;
    color: #536471;
    font-size: 13px;
  }

  .field {
    width: 100%;
    padding: 11px 14px;
    border: 1.5px solid #e7ecf0;
    border-radius: 8px;
    font-size: 15px;
    font-family: inherit;
    background: #f7f9fa;
    color: #0f1419;
    transition: all 0.2s;
    box-sizing: border-box;
    margin: 0;
    resize: vertical;
  }

  .field:focus {
    outline: none;
    border-color: #1d9bf0;
    background: white;
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 8px;
    padding-top: 16px;
    border-top: 1px solid #e7ecf0;
  }

  .btn-cancel {
    padding: 9px 22px;
    border: 1.5px solid #e7ecf0;
    background: none;
    color: #536471;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.15s;
    width: auto;
  }

  .btn-cancel:hover { border-color: #536471; transform: none; }

  .btn-save {
    padding: 9px 24px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
  }

  .btn-save:hover:not(:disabled) { background: #1a8cd8; transform: none; }

  .btn-save:disabled {
    background: #aab8c2;
    cursor: not-allowed;
  }

  .not-logged { text-align: center; color: #536471; }

  @media (max-width: 480px) {
    .form-row { grid-template-columns: 1fr; }
  }
</style>
