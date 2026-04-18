<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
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
  let privacySaving = false;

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
              <input id="username" type="text" value={user.username || ''} readonly class="field" />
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
          <label class="btn-change-photo" for="avatar-input">{avatarFile ? avatarFile.name : "Upload New Photo"}</label>
          <input id="avatar-input" type="file" accept="image/*" on:change={handleAvatarChange} style="display: none;" />
        </div>

        <div class="panel danger-panel">
          <p class="danger-title">Danger Zone</p>
          <p class="danger-text">Permanently delete your account and all associated data. This action cannot be undone.</p>
          <button type="button" class="danger-btn">Delete Account</button>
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
    gap: 12px;
  }

  .settings-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .settings-top h2 {
    margin: 0;
    font-size: 2.55rem;
    color: var(--text);
    text-transform: none;
    letter-spacing: -0.02em;
    line-height: 1;
  }

  .settings-top p {
    color: #8f9aa7;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.11em;
    margin: 6px 0 0;
    font-weight: 700;
  }

  .top-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .top-btn {
    border-radius: 999px;
    padding: 10px 20px;
    border: 1px solid transparent;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.03em;
    text-transform: none;
  }

  .top-btn.ghost {
    background: #050a11;
    color: #e2e7ee;
    border-color: rgba(255, 255, 255, 0.05);
  }

  .top-btn.ghost:hover {
    background: rgba(59, 130, 246, 0.12);
    border-color: rgba(120, 160, 255, 0.28);
  }

  .top-btn.primary {
    background: linear-gradient(90deg, #12d2bb, #08b69f);
    color: #032824;
    box-shadow: 0 8px 20px rgba(6, 197, 176, 0.24);
  }

  .top-btn.primary:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 10px 24px rgba(6, 197, 176, 0.28);
  }

  .top-btn:disabled {
    opacity: 0.58;
    cursor: not-allowed;
  }

  .settings-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 320px;
    gap: 18px;
    align-items: start;
  }

  .settings-main,
  .settings-side {
    min-width: 0;
  }

  .settings-side {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .panel {
    background: var(--card-bg);
    border: 1px solid rgba(255, 255, 255, 0.06);
    border-radius: 18px;
    box-shadow: var(--card-shadow);
  }

  .form-panel {
    padding: 20px;
  }

  .section-title {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 24px;
    color: var(--text);
    margin-bottom: 16px;
    letter-spacing: 0;
    font-weight: 700;
    text-transform: none;
  }

  .dot {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    border: 1px solid rgba(10, 203, 184, 0.38);
    background: radial-gradient(circle at center, rgba(10, 203, 184, 0.34) 20%, rgba(10, 203, 184, 0.08) 60%, transparent 100%);
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px 14px;
  }

  .wide-row {
    grid-template-columns: 1fr;
  }

  .form-group {
    margin-bottom: 12px;
  }

  .form-group label {
    display: block;
    margin-bottom: 7px;
    font-size: 11px;
    font-weight: 700;
    color: #b8c2cd;
    letter-spacing: 0.07em;
    text-transform: uppercase;
  }

  .field {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid rgba(255, 255, 255, 0.05);
    border-radius: 999px;
    font-size: 14px;
    background: #05080c;
    color: var(--text);
    margin: 0;
    resize: vertical;
    min-height: 40px;
  }

  textarea.field {
    border-radius: 16px;
    min-height: 116px;
    padding: 13px 12px;
  }

  .field[readonly] {
    opacity: 0.92;
    color: #d5dee8;
    cursor: default;
  }

  .privacy-panel {
    margin-top: 12px;
    padding: 14px 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .privacy-panel h3 {
    margin: 0;
    font-size: 36px;
    letter-spacing: -0.02em;
  }

  .privacy-panel p {
    margin: 6px 0 0;
    color: #b3bec9;
    font-size: 12px;
  }

  .privacy-switch {
    width: 50px;
    height: 30px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.16);
    position: relative;
    padding: 0;
    flex-shrink: 0;
  }

  .privacy-switch span {
    position: absolute;
    top: 4px;
    left: 4px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: #f2f6fa;
    transition: transform 0.2s ease;
  }

  .privacy-switch.active {
    background: rgba(12, 194, 174, 0.3);
    border-color: rgba(12, 194, 174, 0.4);
  }

  .privacy-switch.active span {
    transform: translateX(20px);
  }

  .about-panel {
    margin-top: 12px;
    padding: 14px 14px;
  }

  .about-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }

  .about-counter {
    font-size: 11px;
    padding: 3px 8px;
    border-radius: 999px;
    color: #d5dee8;
    border: 1px solid rgba(255, 255, 255, 0.09);
    background: rgba(255, 255, 255, 0.03);
  }

  .avatar-panel {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 10px;
    padding: 14px;
  }

  .avatar-label {
    margin: 0;
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.12em;
    color: #d4dae2;
  }

  .avatar-preview {
    width: 122px;
    height: 122px;
    border-radius: 50%;
    padding: 3px;
    background: linear-gradient(145deg, rgba(255, 255, 255, 0.12), rgba(59, 130, 246, 0.18));
  }

  .avatar-img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    border: 1px solid rgba(255, 255, 255, 0.18);
    display: block;
  }

  .avatar-fallback {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    border: 1px solid rgba(255, 255, 255, 0.18);
    background: rgba(59, 130, 246, 0.12);
    color: #e6edf3;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 2rem;
    font-weight: 700;
  }

  .avatar-note {
    margin: 0;
    font-size: 10px;
    line-height: 1.35;
    color: #8894a1;
  }

  .btn-change-photo {
    display: block;
    width: 100%;
    padding: 10px 14px;
    border: 1px solid rgba(255, 255, 255, 0.06);
    border-radius: 999px;
    color: #08ceb8;
    background: #090e14;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.02em;
    cursor: pointer;
    transition: background 0.2s, border-color 0.2s;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-transform: none;
  }

  .btn-change-photo:hover {
    background: rgba(10, 206, 184, 0.1);
    border-color: rgba(10, 206, 184, 0.36);
  }

  .danger-panel {
    padding: 12px;
    border-color: rgba(220, 38, 38, 0.24);
    background: linear-gradient(180deg, rgba(40, 12, 16, 0.88), rgba(28, 8, 12, 0.9));
    box-shadow: 0 10px 24px rgba(0, 0, 0, 0.28), 0 0 0 1px rgba(220, 38, 38, 0.1) inset;
  }

  .danger-title {
    margin: 0;
    color: #ef4444;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    font-size: 11px;
    font-weight: 700;
  }

  .danger-text {
    margin: 8px 0 10px;
    color: #f1c3c7;
    font-size: 10px;
    line-height: 1.4;
  }

  .danger-btn {
    width: 100%;
    border: 1px solid rgba(220, 38, 38, 0.2);
    background: rgba(185, 30, 37, 0.7);
    color: #ffb8bc;
    padding: 9px 10px;
    border-radius: 999px;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.015em;
    text-transform: none;
  }

  .danger-btn:hover {
    background: rgba(220, 38, 38, 0.82);
  }

  .not-logged {
    text-align: center;
    color: var(--muted);
  }

  @media (max-width: 760px) {
    .settings-top {
      flex-direction: column;
      align-items: stretch;
    }

    .top-actions {
      width: 100%;
      justify-content: flex-end;
    }

    .settings-grid {
      grid-template-columns: 1fr;
    }

    .form-row {
      grid-template-columns: 1fr;
    }
  }
</style>
