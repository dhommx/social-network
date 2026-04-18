<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let email="", password="", firstName="", lastName="";
  let dob="", nickname="", about="";
  let avatarFile;
  let msg="";
  let isSubmitting = false;

  function handleFileChange(e) {
    avatarFile = e.target.files[0];
  }

  async function register() {
    if (!email.trim() || !password.trim() || !firstName.trim() || !lastName.trim() || !dob) {
      msg = "Please complete all required fields.";
      return;
    }

    if (password.length < 6) {
      msg = "Password must be at least 6 characters.";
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
      dispatch('register');
    } catch (e) {
      msg = e.message;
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
        <input type="email" placeholder="Email Address" bind:value={email} class="field" autocomplete="email" required />
        <input type="password" placeholder="Password" bind:value={password} class="field" autocomplete="new-password" required />
        <input placeholder="First Name" bind:value={firstName} class="field" autocomplete="given-name" required />
        <input placeholder="Last Name" bind:value={lastName} class="field" autocomplete="family-name" required />
        <input type="date" bind:value={dob} class="field" required />
        <input placeholder="Nickname (optional)" bind:value={nickname} class="field" autocomplete="nickname" />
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
        <p class="msg" role="status" aria-live="polite">{msg}</p>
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
    width: min(1140px, 100%);
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    align-items: stretch;
  }

  .auth-brand-panel,
  .auth-card {
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--glass-bg);
    box-shadow: var(--shadow-lg);
  }

  .auth-brand-panel {
    padding: 42px 38px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 12px;
  }

  .eyebrow {
    margin: 0;
    color: #9AA4AF;
    font-size: 11px;
    letter-spacing: 0.15em;
    text-transform: uppercase;
  }

  .auth-brand-panel h1 {
    color: #E6EDF3;
    font-size: clamp(2.2rem, 3vw, 3.4rem);
    line-height: 0.95;
    text-transform: uppercase;
  }

  .brand-copy {
    margin: 0;
    color: var(--muted);
    font-size: 14px;
    max-width: 42ch;
  }

  .auth-card {
    padding: 34px 32px;
    width: 100%;
    max-width: 520px;
    min-width: 390px;
    justify-self: stretch;
  }

  .logo {
    width: 42px;
    height: 42px;
    border-radius: 12px;
    border: 1px solid rgba(59, 130, 246, 0.5);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 14px;
  }

  h2 {
    margin: 0 0 18px 0;
    font-size: 2rem;
    color: #E6EDF3;
    text-transform: uppercase;
  }

  .form-grid {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 20px;
  }

  .field {
    background: #0F141B;
    border: 1.5px solid #20364d;
    color: #dbedff;
    font-size: 15px;
    padding: 13px 14px;
  }

  .field:focus {
    border-color: var(--primary);
  }

  .textarea {
    resize: vertical;
    min-height: 80px;
  }

  .file-group {
    width: 100%;
  }

  .file-label {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 11px 14px;
    border: 1.5px dashed #29445b;
    border-radius: 8px;
    background: #0F141B;
    color: #9ab7d2;
    cursor: pointer;
    font-size: 13px;
    transition: all 0.2s;
    width: 100%;
    box-sizing: border-box;
  }

  .file-label:hover {
    border-color: var(--primary);
    color: var(--primary);
  }

  .btn-primary {
    width: 100%;
    padding: 13px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    transition: transform 0.2s, box-shadow 0.2s;
    margin-bottom: 16px;
  }

  .btn-primary:hover {
    transform: translateY(-1px);
    box-shadow: 0 0 18px var(--primary-glow);
  }

  .btn-primary:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
    box-shadow: none;
  }

  .divider {
    text-align: center;
    color: #86a1bc;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    margin: 8px 0 16px;
  }

  .btn-outline {
    width: 100%;
    padding: 13px;
    background: rgba(59, 130, 246, 0.08);
    color: var(--primary);
    border: 1.5px solid rgba(59, 130, 246, 0.4);
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    transition: background 0.2s;
  }

  .btn-outline:hover {
    background: rgba(59, 130, 246, 0.16);
  }

  .msg {
    padding: 10px 14px;
    background: rgba(59, 130, 246, 0.14);
    border: 1px solid rgba(59, 130, 246, 0.34);
    color: #bffdf7;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 500;
    margin: 0 0 16px 0;
  }

  @media (max-width: 900px) {
    .auth-shell {
      grid-template-columns: 1fr;
      gap: 14px;
    }

    .auth-brand-panel {
      padding: 26px 22px;
    }

    .auth-card {
      justify-self: stretch;
      max-width: none;
      min-width: 0;
      padding: 24px 20px;
    }
  }
</style>
