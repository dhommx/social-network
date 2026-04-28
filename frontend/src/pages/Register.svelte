<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../lib/api";

  const dispatch = createEventDispatcher();
  const BIO_LIMIT = 300;

  let email="", password="", firstName="", lastName="", username="";
  let dob="", nickname="", about="";
  let avatarFile;
  let avatarError = "";
  let msg="";
  let msgType = "error";
  let isSubmitting = false;
  let errors = {};

  const ALLOWED_AVATAR_TYPES = ["image/jpeg", "image/png", "image/gif", "image/webp"];
  const MAX_AVATAR_SIZE = 5 * 1024 * 1024;

  function verifyImageLoads(file) {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => { URL.revokeObjectURL(url); resolve(); };
      img.onerror = () => { URL.revokeObjectURL(url); reject(); };
      img.src = url;
    });
  }

  $: bioLeft = BIO_LIMIT - about.length;

  function validate() {
    const e = {};

    // Password
    if (!password) {
      e.password = "Password is required.";
    } else if (/\s/.test(password)) {
      e.password = "Password must not contain spaces.";
    } else if (password.length < 8) {
      e.password = "Password must be at least 8 characters.";
    } else if (!/[a-z]/.test(password)) {
      e.password = "Password must include a lowercase letter.";
    } else if (!/[A-Z]/.test(password)) {
      e.password = "Password must include an uppercase letter.";
    } else if (!/[0-9]/.test(password)) {
      e.password = "Password must include a number.";
    } else if (!/[^a-zA-Z0-9]/.test(password)) {
      e.password = "Password must include a symbol (e.g. !@#$%).";
    }

    // Username
    if (!username.trim()) {
      e.username = "Username is required.";
    } else if (/\s/.test(username)) {
      e.username = "Username must not contain spaces.";
    } else if (username.length > 10) {
      e.username = "Username must be 10 characters or less.";
    } else if (!/^[a-zA-Z0-9_]+$/.test(username)) {
      e.username = "Only letters, numbers, and underscores are allowed.";
    }

    // First name
    if (!firstName.trim()) {
      e.firstName = "First name is required.";
    } else if (/[0-9]/.test(firstName)) {
      e.firstName = "First name must not contain numbers.";
    } else if (firstName.trim().length > 20) {
      e.firstName = "First name must be 20 characters or less.";
    }

    // Last name
    if (!lastName.trim()) {
      e.lastName = "Last name is required.";
    } else if (/[0-9]/.test(lastName)) {
      e.lastName = "Last name must not contain numbers.";
    } else if (lastName.trim().length > 20) {
      e.lastName = "Last name must be 20 characters or less.";
    }

    // Date of birth
    if (!dob) {
      e.dob = "Date of birth is required.";
    } else {
      const dobDate = new Date(dob);
      const today = new Date();
      today.setHours(0, 0, 0, 0);
      if (dobDate > today) {
        e.dob = "Date of birth cannot be in the future.";
      }
    }

    // Bio
    if (about.length > BIO_LIMIT) {
      e.about = `Bio must be ${BIO_LIMIT} characters or less (${about.length - BIO_LIMIT} over).`;
    }

    errors = e;
    return Object.keys(e).length === 0;
  }

  async function handleFileChange(e) {
    avatarError = "";
    const file = e.target.files[0];
    if (!file) return;
    if (!ALLOWED_AVATAR_TYPES.includes(file.type)) {
      avatarError = "Only JPG, PNG, GIF, or WebP images are allowed.";
      e.target.value = "";
      return;
    }
    if (file.size > MAX_AVATAR_SIZE) {
      avatarError = "Avatar must be 5 MB or less.";
      e.target.value = "";
      return;
    }
    try {
      await verifyImageLoads(file);
      avatarFile = file;
    } catch {
      avatarError = "File is not a valid image.";
      e.target.value = "";
    }
  }

  async function register() {
    if (!validate()) return;

    isSubmitting = true;
    msg = "";

    const form = new FormData();
    form.append("email", email);
    form.append("password", password);
    form.append("firstName", firstName.trim());
    form.append("lastName", lastName.trim());
    form.append("dob", dob);
    form.append("username", username.trim());
    form.append("nickname", nickname);
    form.append("about", about);
    if (avatarFile) form.append("avatar", avatarFile);

    try {
      const res = await api("/register", { method: "POST", body: form });
      msg = res.message;
      msgType = "success";
      dispatch('register');
    } catch (e) {
      msg = e instanceof Error ? e.message : "Registration failed.";
      msgType = "error";
    } finally {
      isSubmitting = false;
    }
  }

  function switchToLogin() {
    dispatch('switchToLogin');
  }
</script>

<div class="auth-wrap">
  <section class="auth-shell">
    <aside class="auth-brand-panel">
      <p class="eyebrow">New here?</p>
      <h1>Create your account</h1>
      <p class="brand-copy">Create your profile to start posting, following people, and joining groups.</p>
    </aside>

    <div class="auth-card">
      <div class="logo">✦</div>
      <h2>Register</h2>

      <form class="form-grid" on:submit|preventDefault={register}>

        <div class="field-wrap">
          <input type="email" placeholder="Email Address" bind:value={email}
            class="field" class:field-error={msg === 'Email is already taken'}
            autocomplete="email" required />
        </div>

        <div class="field-wrap">
          <input placeholder="Username" bind:value={username}
            class="field" class:field-error={errors.username || msg === 'Username is already taken'}
            autocomplete="username" maxlength="10" required />
          {#if errors.username}
            <span class="err-hint">{errors.username}</span>
          {:else}
            <span class="hint">Max 10 characters, letters/numbers/underscores only</span>
          {/if}
        </div>

        <div class="field-wrap">
          <input type="password" placeholder="Password" bind:value={password}
            class="field" class:field-error={errors.password}
            autocomplete="new-password" required />
          {#if errors.password}
            <span class="err-hint">{errors.password}</span>
          {:else}
            <span class="hint">Min 8 chars · upper & lower · number · symbol · no spaces</span>
          {/if}
        </div>

        <div class="field-wrap">
          <input placeholder="First Name" bind:value={firstName}
            class="field" class:field-error={errors.firstName}
            autocomplete="given-name" maxlength="20" required />
          {#if errors.firstName}
            <span class="err-hint">{errors.firstName}</span>
          {/if}
        </div>

        <div class="field-wrap">
          <input placeholder="Last Name" bind:value={lastName}
            class="field" class:field-error={errors.lastName}
            autocomplete="family-name" maxlength="20" required />
          {#if errors.lastName}
            <span class="err-hint">{errors.lastName}</span>
          {/if}
        </div>

        <div class="field-wrap">
          <label class="field-label" for="dob-input">Date of Birth</label>
          <input id="dob-input" type="date" bind:value={dob}
            class="field" class:field-error={errors.dob}
            max={new Date().toISOString().split('T')[0]} required />
          {#if errors.dob}
            <span class="err-hint">{errors.dob}</span>
          {/if}
        </div>

        <div class="field-wrap">
          <input placeholder="Nickname (optional)" bind:value={nickname}
            class="field" class:field-error={msg === 'Nickname is already taken'}
            autocomplete="nickname" />
        </div>

        <div class="field-wrap">
          <textarea placeholder="About me (optional)" bind:value={about}
            class="field textarea" class:field-error={errors.about}
            rows="3" maxlength={BIO_LIMIT}></textarea>
          <span class="bio-counter" class:bio-over={bioLeft < 0}>{about.length}/{BIO_LIMIT}</span>
          {#if errors.about}
            <span class="err-hint">{errors.about}</span>
          {/if}
        </div>

        <div class="file-group">
          <label class="file-label" for="avatar-file" class:file-label-error={avatarError}>
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M9 16h6v-6h4l-7-7-7 7h4zm-4 2h14v2H5z"/></svg>
            {avatarFile ? avatarFile.name : "Upload avatar (optional)"}
          </label>
          <input type="file" id="avatar-file" accept="image/jpeg,image/png,image/gif,image/webp" on:change={handleFileChange} style="display:none" />
          {#if avatarError}
            <span class="err-hint">{avatarError}</span>
          {/if}
        </div>

        <button type="submit" class="btn-primary" disabled={isSubmitting}>
          {isSubmitting ? "Creating..." : "Create account"}
        </button>
      </form>

      {#if msg}
        <p class="msg" class:msg-error={msgType === 'error'} role="status" aria-live="polite">{msg}</p>
      {/if}

      <div class="divider">Already have an account?</div>
      <button type="button" on:click={switchToLogin} class="btn-outline">Login</button>
    </div>
  </section>
</div>

<style>
  .auth-wrap {
    width: 100%;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .auth-shell {
    width: min(1120px, 100%);
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 18px;
    align-items: stretch;
  }

  .auth-brand-panel,
  .auth-card {
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-lg);
    background: var(--glass-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    box-shadow: var(--shadow-xl);
  }

  .auth-brand-panel {
    padding: 46px 40px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 14px;
    position: relative;
    overflow: hidden;
  }

  .auth-brand-panel::before {
    content: '';
    position: absolute;
    bottom: -30%;
    left: -15%;
    width: 55%;
    height: 70%;
    background: radial-gradient(ellipse, var(--primary-subtle) 0%, transparent 70%);
    pointer-events: none;
  }

  .eyebrow {
    margin: 0;
    color: var(--primary);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.18em;
    text-transform: uppercase;
  }

  .auth-brand-panel h1 {
    color: var(--text);
    font-size: clamp(2.2rem, 3vw, 3.4rem);
    line-height: 0.95;
    text-transform: uppercase;
    letter-spacing: -0.01em;
  }

  .brand-copy {
    margin: 0;
    color: var(--muted);
    font-size: 14px;
    max-width: 42ch;
    line-height: 1.6;
  }

  .auth-card {
    padding: 36px 32px;
    width: 100%;
    max-width: 520px;
    min-width: 360px;
    justify-self: stretch;
  }

  .logo {
    width: 42px;
    height: 42px;
    border-radius: 13px;
    border: 1.5px solid var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 16px;
    font-size: 18px;
    text-shadow: var(--shadow-neon);
  }

  h2 {
    margin: 0 0 18px;
    font-size: 1.9rem;
    color: var(--text);
    text-transform: uppercase;
    letter-spacing: -0.01em;
  }

  .form-grid {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin-bottom: 18px;
  }

  .field-wrap {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .field-label {
    font-size: 11px;
    font-weight: 600;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.08em;
    padding-left: 2px;
  }

  .hint {
    font-size: 11px;
    color: var(--muted);
    padding-left: 4px;
  }

  .err-hint {
    font-size: 11px;
    color: var(--danger);
    font-weight: 500;
    padding-left: 4px;
  }

  .bio-counter {
    font-size: 11px;
    color: var(--muted);
    text-align: right;
    padding-right: 4px;
  }

  .bio-over {
    color: var(--danger);
    font-weight: 600;
  }

  .field {
    background: var(--input-bg);
    border: 1.5px solid var(--input-border);
    color: var(--text);
    font-size: 14px;
    padding: 11px 14px;
    border-radius: 13px;
  }

  .field:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .textarea {
    resize: vertical;
    min-height: 78px;
  }

  .file-group {
    width: 100%;
  }

  .file-label {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 11px 14px;
    border: 1.5px dashed var(--border-strong);
    border-radius: 13px;
    background: var(--input-bg);
    color: var(--muted);
    cursor: pointer;
    font-size: 13px;
    transition: all 0.2s;
    width: 100%;
    box-sizing: border-box;
  }

  .file-label:hover {
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
  }

  .file-label-error {
    border-color: var(--danger);
    color: var(--danger);
  }

  .btn-primary {
    width: 100%;
    padding: 13px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    margin-top: 6px;
    margin-bottom: 4px;
    transition: transform 0.2s, box-shadow 0.2s;
  }

  .btn-primary:hover {
    transform: translateY(-1px);
    box-shadow: 0 6px 22px var(--primary-glow);
  }

  .btn-primary:disabled {
    opacity: 0.55;
    cursor: not-allowed;
    transform: none;
    box-shadow: none;
  }

  .divider {
    text-align: center;
    color: var(--muted);
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    margin: 14px 0;
    position: relative;
  }

  .divider::before,
  .divider::after {
    content: '';
    position: absolute;
    top: 50%;
    width: 28%;
    height: 1px;
    background: var(--border);
  }

  .divider::before { left: 0; }
  .divider::after  { right: 0; }

  .btn-outline {
    width: 100%;
    padding: 13px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1.5px solid var(--primary-border);
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    transition: background 0.2s, box-shadow 0.2s;
  }

  .btn-outline:hover {
    background: var(--nav-active-bg);
    box-shadow: 0 4px 16px var(--primary-glow);
  }

  .msg {
    padding: 10px 14px;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    border-radius: 10px;
    font-size: 13px;
    font-weight: 500;
    margin: 0 0 14px;
  }

  .msg-error {
    background: var(--danger-subtle);
    border-color: var(--danger);
    color: var(--danger);
  }

  .field-error {
    border-color: var(--danger) !important;
  }

  @media (max-width: 900px) {
    .auth-shell {
      grid-template-columns: 1fr;
      gap: 14px;
    }

    .auth-brand-panel {
      padding: 28px 24px;
    }

    .auth-card {
      justify-self: stretch;
      max-width: none;
      min-width: 0;
      padding: 24px 20px;
    }
  }
</style>
