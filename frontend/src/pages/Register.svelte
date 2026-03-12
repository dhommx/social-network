<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let email="", password="", firstName="", lastName="";
  let dob="", nickname="", about="";
  let avatarFile;
  let msg="";

  function handleFileChange(e) {
    avatarFile = e.target.files[0];
  }

  async function register() {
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
    }
  }

  function switchToLogin() {
    dispatch('switchToLogin');
  }
</script>

<div class="auth-wrap">
  <div class="auth-card">
    <div class="logo">✦</div>
    <h1>Create your account</h1>

    <div class="form-grid">
      <input type="email" placeholder="Email" bind:value={email} class="field" />
      <input type="password" placeholder="Password" bind:value={password} class="field" />
      <input placeholder="First Name" bind:value={firstName} class="field" />
      <input placeholder="Last Name" bind:value={lastName} class="field" />
      <input type="date" bind:value={dob} class="field" />
      <input placeholder="Nickname (optional)" bind:value={nickname} class="field" />
      <textarea placeholder="About me (optional)" bind:value={about} class="field textarea" rows="3"></textarea>
      <div class="file-group">
        <label class="file-label" for="avatar-file">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M9 16h6v-6h4l-7-7-7 7h4zm-4 2h14v2H5z"/></svg>
          {avatarFile ? avatarFile.name : "Upload avatar (optional)"}
        </label>
        <input type="file" id="avatar-file" accept="image/*" on:change={handleFileChange} style="display:none" />
      </div>
    </div>

    <button on:click={register} class="btn-primary">Create Account</button>

    {#if msg}
      <p class="msg">{msg}</p>
    {/if}

    <div class="divider">Already have an account?</div>
    <button on:click={switchToLogin} class="btn-outline">Sign in</button>
  </div>
</div>

<style>
  .auth-wrap {
    width: 100%;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 32px 16px;
    min-height: 100vh;
  }

  .auth-card {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 40px 36px 32px;
    width: 100%;
    max-width: 460px;
    box-shadow: 0 4px 24px rgba(0, 0, 0, 0.06);
  }

  .logo {
    font-size: 2.6rem;
    text-align: center;
    margin-bottom: 14px;
    color: #1d9bf0;
  }

  h1 {
    margin: 0 0 24px 0;
    font-size: 1.5rem;
    font-weight: 800;
    color: #0f1419;
    text-align: center;
  }

  .form-grid {
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-bottom: 20px;
  }

  .field {
    width: 100%;
    padding: 13px 16px;
    border: 1.5px solid #e7ecf0;
    border-radius: 8px;
    font-size: 15px;
    font-family: inherit;
    color: #0f1419;
    background: #f7f9fa;
    transition: all 0.2s;
    box-sizing: border-box;
    margin: 0;
  }

  .field:focus {
    outline: none;
    border-color: #1d9bf0;
    background: white;
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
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
    padding: 12px 16px;
    border: 1.5px dashed #e7ecf0;
    border-radius: 8px;
    background: #f7f9fa;
    color: #536471;
    cursor: pointer;
    font-size: 14px;
    transition: all 0.2s;
    width: 100%;
    box-sizing: border-box;
  }

  .file-label:hover {
    border-color: #1d9bf0;
    color: #1d9bf0;
  }

  .btn-primary {
    width: 100%;
    padding: 14px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.2s;
    margin-bottom: 16px;
  }

  .btn-primary:hover {
    background: #1a8cd8;
    transform: none;
  }

  .divider {
    text-align: center;
    color: #536471;
    font-size: 14px;
    margin: 8px 0 16px;
  }

  .btn-outline {
    width: 100%;
    padding: 14px;
    background: none;
    color: #1d9bf0;
    border: 1.5px solid #1d9bf0;
    border-radius: 999px;
    font-size: 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.2s;
  }

  .btn-outline:hover {
    background: #e8f5fd;
    transform: none;
  }

  .msg {
    padding: 10px 14px;
    background: #e8f5e8;
    color: #2e7d32;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    text-align: center;
    margin: 0 0 16px 0;
  }
</style>
