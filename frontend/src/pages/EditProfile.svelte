<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import { showAlert, showConfirm } from "../stores/dialogStore.js";

  const dispatch = createEventDispatcher();

  let user = null;
  let formData = {
    firstName: '',
    lastName: '',
    username: '',
    nickname: '',
    about: '',
    dob: ''
  };
  let avatarFile = null;
  let avatarError = "";
  let isLoading = false;
  let privacySaving = false;

  const ALLOWED_AVATAR_TYPES = ["image/jpeg", "image/png", "image/gif", "image/webp"];
  const MAX_AVATAR_SIZE = 5 * 1024 * 1024;

  function validateAvatarImage(file) {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => { URL.revokeObjectURL(url); resolve(); };
      img.onerror = () => { URL.revokeObjectURL(url); reject(new Error("Invalid image file.")); };
      img.src = url;
    });
  }

  async function load() {
    try {
      user = await api("/me");
      formData = {
        firstName: user.firstName || '',
        lastName: user.lastName || '',
        username: user.username || '',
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
      data.append('username', formData.username);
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
      showAlert('Profile updated successfully!');
    } catch (e) {
      console.error("Failed to update profile:", e);
      showAlert('Failed to update profile: ' + e.message);
    } finally {
      isLoading = false;
    }
  }

  async function handleAvatarChange(event) {
    avatarError = "";
    const file = event.target.files[0];
    if (!file) return;
    if (!ALLOWED_AVATAR_TYPES.includes(file.type)) {
      avatarError = "Only JPG, PNG, GIF, or WebP images are allowed.";
      event.target.value = "";
      return;
    }
    if (file.size > MAX_AVATAR_SIZE) {
      avatarError = "File must be 5MB or less.";
      event.target.value = "";
      return;
    }
    try {
      await validateAvatarImage(file);
      avatarFile = file;
    } catch {
      avatarError = "Invalid image file.";
      event.target.value = "";
    }
  }

  function toProfile() {
    dispatch('toProfile');
  }

  async function deleteAccount() {
    const confirmed = await showConfirm(
      "This will permanently delete your account and all associated data. This cannot be undone.",
      () => {},
      null,
      "Delete Account",
      { confirmText: "Delete", confirmVariant: "danger" }
    );
    if (!confirmed) return;
    try {
      await api("/delete-account", { method: "DELETE" });
      dispatch('accountDeleted');
    } catch (e) {
      showAlert(e instanceof Error ? e.message : "Failed to delete account.");
    }
  }

  async function togglePrivacy() {
    if (!user || privacySaving) return;
    const next = !user.isPrivate;
    privacySaving = true;
    try {
      await api("/update-privacy", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ isPrivate: next })
      });
      user = { ...user, isPrivate: next };
    } catch (e) {
      console.error("Failed to update privacy:", e);
    } finally {
      privacySaving = false;
    }
  }

  onMount(load);
</script>

{#if user}
  <div class="settings-page">
    <header class="settings-top">
      <div>
        <h2>Profile Setings</h2>
        <p>MANAGE YOUR PRESENCE AND ACCOUNT</p>
      </div>

      <div class="top-actions">
        <button type="button" class="top-btn ghost" on:click={toProfile}>Cancel</button>
        <button type="button" class="top-btn primary" on:click={saveProfile} disabled={isLoading}>
          {isLoading ? "Saving..." : "Save Changes"}
        </button>
      </div>
    </header>

    <div class="settings-grid">
      <section class="settings-main">
        <form id="profile-settings-form" on:submit|preventDefault={saveProfile} class="panel form-panel">
          <div class="section-title"><span class="dot"></span> General Info</div>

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
              <label for="username">Username</label>
              <input id="username" type="text" bind:value={formData.username} class="field" required />
            </div>
            <div class="form-group">
              <label for="nickname">Nickname</label>
              <input id="nickname" type="text" bind:value={formData.nickname} class="field" />
            </div>
          </div>

          <div class="form-row wide-row">
            <div class="form-group">
              <label for="email">Email Address</label>
              <input id="email" type="email" value={user.email || ''} readonly class="field" />
            </div>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="dob">Date of Birth</label>
              <input id="dob" type="date" bind:value={formData.dob} required class="field" />
            </div>
            <div class="form-group">
              <label for="password">Password</label>
              <input id="password" type="password" value="password" readonly class="field" />
            </div>
          </div>
        </form>

        <div class="panel privacy-panel">
          <div>
            <h3>Profile Privacy</h3>
            <p>When private, only people you approve can see your posts.</p>
          </div>
          <button type="button" class="privacy-switch" class:active={user.isPrivate} on:click={togglePrivacy} disabled={privacySaving} aria-label="Toggle profile privacy">
            <span></span>
          </button>
        </div>

        <div class="panel about-panel">
          <div class="about-head">
            <div class="section-title"><span class="dot"></span> About You</div>
            <span class="about-counter">{(formData.about || '').length} / 300</span>
          </div>
          <textarea id="about" bind:value={formData.about} rows="5" maxlength="300" class="field" placeholder="Share something about yourself..."></textarea>
        </div>
      </section>

      <aside class="settings-side">
        <div class="panel avatar-panel">
          <p class="avatar-label">Avatar</p>
          <div class="avatar-preview">
            {#if user.avatar}
              <img src={fileUrl(user.avatar)} alt="Avatar" class="avatar-img" />
            {:else}
              <div class="avatar-fallback">{user.firstName.charAt(0).toUpperCase()}</div>
            {/if}
          </div>
          <p class="avatar-note">Recommended: Square JPG or PNG, max 5MB</p>
          {#if avatarError}<p class="avatar-error">{avatarError}</p>{/if}
          <label class="btn-change-photo" for="avatar-input">{avatarFile ? avatarFile.name : "Upload New Photo"}</label>
          <input id="avatar-input" type="file" accept="image/jpeg,image/png,image/gif,image/webp" on:change={handleAvatarChange} style="display: none;" />
        </div>

        <div class="panel danger-panel">
          <p class="danger-title">Danger Zone</p>
          <p class="danger-text">Permanently delete your account and all associated data. This action cannot be undone.</p>
          <button type="button" class="danger-btn" on:click={deleteAccount}>Delete Account</button>
        </div>
      </aside>
    </div>
  </div>
{:else}
  <p class="not-logged">Not logged in</p>
{/if}

<style>
  .settings-page {
    width: 100%;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .settings-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .settings-top h2 {
    margin: 0;
    font-size: 2.4rem;
    color: var(--text);
    text-transform: none;
    letter-spacing: -0.02em;
    line-height: 1;
    font-weight: 800;
  }

  .settings-top p {
    color: var(--muted);
    font-size: 10px;
    text-transform: uppercase;
    letter-spacing: 0.12em;
    margin: 7px 0 0;
    font-weight: 700;
  }

  .top-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .top-btn {
    border-radius: 999px;
    padding: 10px 20px;
    border: 1px solid transparent;
    font-size: 13px;
    font-weight: 700;
    letter-spacing: 0.02em;
    transition: all 0.2s;
  }

  .top-btn.ghost {
    background: var(--surface);
    color: var(--text-2);
    border-color: var(--border);
  }

  .top-btn.ghost:hover {
    background: var(--primary-subtle);
    border-color: var(--primary-border);
    color: var(--primary);
  }

  .top-btn.primary {
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    box-shadow: 0 4px 16px var(--primary-glow);
  }

  .top-btn.primary:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 8px 22px var(--primary-glow);
  }

  .top-btn:disabled { opacity: 0.55; cursor: not-allowed; }

  .settings-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 300px;
    gap: 16px;
    align-items: start;
  }

  .settings-main, .settings-side { min-width: 0; }

  .settings-side {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .panel {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    box-shadow: var(--card-shadow);
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .form-panel { padding: 22px; }

  .section-title {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    font-size: 20px;
    color: var(--text);
    margin-bottom: 18px;
    letter-spacing: -0.01em;
    font-weight: 700;
  }

  .dot {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    border: 1.5px solid var(--primary-border);
    background: radial-gradient(circle at center, var(--primary-subtle) 20%, transparent 100%);
    flex-shrink: 0;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px 14px;
  }

  .wide-row { grid-template-columns: 1fr; }

  .form-group { margin-bottom: 10px; }

  .form-group label {
    display: block;
    margin-bottom: 6px;
    font-size: 11px;
    font-weight: 700;
    color: var(--muted);
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .field {
    width: 100%;
    padding: 10px 14px;
    border: 1.5px solid var(--input-border);
    border-radius: 12px;
    font-size: 14px;
    background: var(--input-bg);
    color: var(--text);
    margin: 0;
    resize: vertical;
    min-height: 40px;
    font-family: inherit;
    transition: border-color 0.2s, box-shadow 0.2s;
  }

  .field:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .field::placeholder { color: var(--placeholder); }

  textarea.field {
    border-radius: var(--radius-sm);
    min-height: 112px;
    padding: 12px 14px;
  }

  .field[readonly] {
    opacity: 0.7;
    cursor: default;
    color: var(--text-2);
  }

  .privacy-panel {
    margin-top: 10px;
    padding: 16px 18px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
  }

  .privacy-panel h3 {
    margin: 0;
    font-size: 1.4rem;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .privacy-panel p {
    margin: 5px 0 0;
    color: var(--muted);
    font-size: 13px;
    line-height: 1.5;
  }

  .privacy-switch {
    width: 48px;
    height: 28px;
    border-radius: 999px;
    border: 1.5px solid var(--border-strong);
    background: var(--surface);
    position: relative;
    padding: 0;
    flex-shrink: 0;
    transition: background 0.22s, border-color 0.22s;
  }

  .privacy-switch span {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--muted);
    transition: transform 0.22s ease, background 0.22s;
  }

  .privacy-switch.active {
    background: var(--nav-active-bg);
    border-color: var(--primary-border);
  }

  .privacy-switch.active span {
    transform: translateX(20px);
    background: var(--primary);
  }

  .about-panel {
    margin-top: 10px;
    padding: 16px 18px;
  }

  .about-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 12px;
  }

  .about-counter {
    font-size: 11px;
    padding: 3px 10px;
    border-radius: 999px;
    color: var(--muted);
    border: 1px solid var(--border);
    background: var(--surface);
  }

  .avatar-panel {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 10px;
    padding: 18px 16px;
  }

  .avatar-label {
    margin: 0;
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.12em;
    color: var(--muted);
  }

  .avatar-preview {
    width: 110px;
    height: 110px;
    border-radius: 50%;
    padding: 3px;
    background: linear-gradient(145deg, var(--primary-border), var(--border));
  }

  .avatar-img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid var(--glass-highlight);
    display: block;
  }

  .avatar-fallback {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 2rem;
    font-weight: 700;
    border: 2px solid var(--glass-highlight);
  }

  .avatar-error {
    margin: 0;
    font-size: 11px;
    color: var(--danger);
  }

  .avatar-note {
    margin: 0;
    font-size: 10px;
    line-height: 1.4;
    color: var(--muted-2);
  }

  .btn-change-photo {
    display: block;
    width: 100%;
    padding: 9px 14px;
    border: 1.5px solid var(--primary-border);
    border-radius: 999px;
    color: var(--primary);
    background: var(--primary-subtle);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.02em;
    cursor: pointer;
    transition: background 0.2s, box-shadow 0.2s;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .btn-change-photo:hover {
    background: var(--nav-active-bg);
    box-shadow: 0 4px 12px var(--primary-glow);
  }

  .danger-panel {
    padding: 14px 16px;
    border-color: rgba(244, 63, 94, 0.22);
    background: var(--danger-subtle);
  }

  .danger-title {
    margin: 0;
    color: var(--danger);
    text-transform: uppercase;
    letter-spacing: 0.08em;
    font-size: 11px;
    font-weight: 700;
  }

  .danger-text {
    margin: 8px 0 12px;
    color: var(--muted);
    font-size: 12px;
    line-height: 1.5;
  }

  .danger-btn {
    width: 100%;
    border: 1.5px solid rgba(244, 63, 94, 0.3);
    background: transparent;
    color: var(--danger);
    padding: 9px 12px;
    border-radius: 999px;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.02em;
    transition: background 0.2s, border-color 0.2s;
  }

  .danger-btn:hover {
    background: rgba(244, 63, 94, 0.15);
    border-color: rgba(244, 63, 94, 0.5);
  }

  .not-logged { text-align: center; color: var(--muted); }

  @media (max-width: 760px) {
    .settings-top { flex-direction: column; align-items: stretch; }
    .top-actions { width: 100%; justify-content: flex-end; }
    .settings-grid { grid-template-columns: 1fr; }
    .form-row { grid-template-columns: 1fr; }
  }
</style>
