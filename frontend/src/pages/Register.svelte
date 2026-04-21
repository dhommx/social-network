<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let email="", password="", firstName="", lastName="";
  let dob="", nickname="", about="";
  let avatarFile;
  let msg="";
  let msgType = "error";
  let isSubmitting = false;

  function handleFileChange(e) {
    avatarFile = e.target.files[0];
  }

  async function register() {
    if (!email.trim() || !password.trim() || !firstName.trim() || !lastName.trim() || !dob) {
      msg = "Please complete all required fields.";
      msgType = "error";
      return;
    }

    if (password.length < 6) {
      msg = "Password must be at least 6 characters.";
      msgType = "error";
      return;
    }

    isSubmitting = true;
    msg = "";

    const form = new FormData();

    form.append("email", email);
    form.append("password", password);
    form.append("firstName", firstName);
    form.append("lastName", lastName);
    form.append("dob", dob);
    form.append("nickname", nickname);
    form.append("about", about);

    if (avatarFile) form.append("avatar", avatarFile);

    try {
      const res = await api("/register", {
        method: "POST",
        body: form
      });
      msg = res.message;
      msgType = "success";
      dispatch('register');
    } catch (e) {
      msg = e.message;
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
        <input type="email" placeholder="Email Address" bind:value={email} class="field" class:field-error={msg === 'Email is already taken'} autocomplete="email" required />
        <input type="password" placeholder="Password" bind:value={password} class="field" autocomplete="new-password" required />
        <input placeholder="First Name" bind:value={firstName} class="field" autocomplete="given-name" required />
        <input placeholder="Last Name" bind:value={lastName} class="field" autocomplete="family-name" required />
        <input type="date" bind:value={dob} class="field" required />
        <input placeholder="Nickname (optional)" bind:value={nickname} class="field" class:field-error={msg === 'Nickname is already taken'} autocomplete="nickname" />
        <textarea placeholder="About me (optional)" bind:value={about} class="field textarea" rows="3" maxlength="300"></textarea>
        <div class="file-group">
          <label class="file-label" for="avatar-file">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M9 16h6v-6h4l-7-7-7 7h4zm-4 2h14v2H5z"/></svg>
            {avatarFile ? avatarFile.name : "Upload avatar (optional)"}
          </label>
          <input type="file" id="avatar-file" accept="image/*" on:change={handleFileChange} style="display:none" />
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
    gap: 9px;
    margin-bottom: 18px;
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
