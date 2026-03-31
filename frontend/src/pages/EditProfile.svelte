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
      <p class="subtitle">Manage your profile and account</p>
    </div>

    <div class="settings-grid">
      <section class="settings-main">
        <form on:submit|preventDefault={saveProfile} class="form-card">
          <div class="section-title">General Info</div>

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

          <div class="form-row">
            <div class="form-group">
              <label for="nickname">Nickname <span class="optional">(optional)</span></label>
              <input id="nickname" type="text" bind:value={formData.nickname} class="field" />
            </div>
            <div class="form-group">
              <label for="dob">Date of Birth</label>
              <input id="dob" type="date" bind:value={formData.dob} required class="field" />
            </div>
          </div>

          <div class="form-group">
            <label for="about">About <span class="optional">(optional)</span></label>
            <textarea id="about" bind:value={formData.about} rows="4" class="field"></textarea>
          </div>

          <div class="form-actions">
            <button type="button" on:click={toProfile} class="btn-cancel">Cancel</button>
            <button type="submit" class="btn-save" disabled={isLoading}>
              {isLoading ? "Saving..." : "Save Changes"}
            </button>
          </div>
        </form>
      </section>

      <aside class="settings-side">
        <div class="avatar-card">
          <p class="avatar-label">Avatar</p>
          <div class="avatar-preview">
            {#if user.avatar}
              <img src={"http://localhost:8080/" + user.avatar} alt="Avatar" class="avatar-img" />
            {:else}
              <div class="avatar-fallback">
                {user.firstName.charAt(0).toUpperCase()}
              </div>
            {/if}
          </div>

          <label class="btn-change-photo" for="avatar-input">
            {avatarFile ? avatarFile.name : "Upload New Photo"}
          </label>
          <input id="avatar-input" type="file" accept="image/*" on:change={handleAvatarChange} style="display: none;" />
        </div>

        <div class="danger-card">
          <p class="danger-title">Danger Zone</p>
          <p class="danger-text">Return to your profile before leaving this screen.</p>
          <button type="button" class="danger-btn" on:click={toProfile}>Back to Profile</button>
        </div>
      </aside>
    </div>
  </div>
{:else}
  <p class="not-logged">Not logged in</p>
{/if}

<style>
  .edit-page {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .page-header {
    margin-bottom: 4px;
  }

  .page-header h2 {
    font-size: 2.05rem;
    color: #E6EDF3;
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

  .settings-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 300px;
    gap: 14px;
    align-items: start;
  }

  .settings-main,
  .settings-side {
    min-width: 0;
  }

  .settings-side {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .avatar-card,
  .form-card,
  .danger-card {
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-md);
    box-shadow: var(--card-shadow);
  }

  .form-card {
    padding: 20px;
  }

  .section-title {
    font-size: 14px;
    color: var(--text);
    margin-bottom: 16px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 700;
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
    border: 1.5px solid rgba(255,255,255,0.06);
    border-radius: 12px;
    font-size: 14px;
    background: #0F141B;
    color: var(--text);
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
    border: 1px solid rgba(255,255,255,0.06);
    background: #0F141B;
    color: #a6bfd5;
    border-radius: 12px;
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
    background: linear-gradient(90deg, var(--primary), var(--primary-strong));
    color: #ffffff;
    border: none;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    transition: transform 0.2s, box-shadow 0.2s;
    width: auto;
  }

  .btn-save:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 0 18px var(--primary-glow);
  }

  .btn-save:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .avatar-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 14px;
    padding: 18px;
  }

  .avatar-label {
    font-size: 11px;
    font-weight: 600;
    color: #9ab7d2;
    margin: 0;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .avatar-img {
    width: 118px;
    height: 118px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid rgba(59, 130, 246, 0.35);
    display: block;
  }

  .avatar-fallback {
    width: 118px;
    height: 118px;
    border-radius: 50%;
    border: 2px solid rgba(59, 130, 246, 0.35);
    background: rgba(59, 130, 246, 0.12);
    color: #E6EDF3;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 2rem;
    font-weight: 700;
  }

  .btn-change-photo {
    display: inline-block;
    padding: 8px 14px;
    border: 1.5px solid rgba(59, 130, 246, 0.35);
    border-radius: 999px;
    color: var(--primary);
    background: rgba(59, 130, 246, 0.07);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: background 0.2s;
    max-width: 100%;
    width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-transform: uppercase;
  }

  .btn-change-photo:hover {
    background: rgba(59, 130, 246, 0.14);
  }

  .danger-card {
    padding: 14px;
    border-color: rgba(220, 38, 38, 0.24);
    background: linear-gradient(180deg, rgba(32, 10, 14, 0.88), rgba(24, 8, 12, 0.88));
    box-shadow: 0 10px 24px rgba(0, 0, 0, 0.28), 0 0 0 1px rgba(220, 38, 38, 0.1) inset;
  }

  .danger-title {
    margin: 0;
    color: #EF4444;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    font-size: 11px;
    font-weight: 700;
  }

  .danger-text {
    margin: 8px 0 12px;
    color: #f2bcc0;
    font-size: 12px;
    line-height: 1.4;
  }

  .danger-btn {
    width: 100%;
    border: 1px solid rgba(220, 38, 38, 0.35);
    background: #A12828;
    color: #ffb3b8;
    padding: 8px 10px;
    border-radius: 10px;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }

  .danger-btn:hover {
    background: rgba(255, 95, 103, 0.2);
  }

  .not-logged {
    text-align: center;
    color: var(--muted);
  }

  @media (max-width: 760px) {
    .settings-grid {
      grid-template-columns: 1fr;
    }

    .form-row {
      grid-template-columns: 1fr;
    }
  }
</style>
