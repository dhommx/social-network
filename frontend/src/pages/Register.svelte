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

<h2>Register</h2>

<div class="form-grid">
  <div class="form-group">
    <input type="email" placeholder="Email" bind:value={email} class="input" />
  </div>
  <div class="form-group">
    <input type="password" placeholder="Password" bind:value={password} class="input" />
  </div>
  <div class="form-group">
    <input placeholder="First Name" bind:value={firstName} class="input" />
  </div>
  <div class="form-group">
    <input placeholder="Last Name" bind:value={lastName} class="input" />
  </div>
  <div class="form-group">
    <input type="date" bind:value={dob} class="input" />
  </div>
  <div class="form-group">
    <input placeholder="Nickname (optional)" bind:value={nickname} class="input" />
  </div>
  <div class="form-group full-width">
    <textarea placeholder="About me (optional)" bind:value={about} class="input textarea"></textarea>
  </div>
  <div class="form-group full-width">
    <input type="file" accept="image/*" on:change={handleFileChange} class="input file" />
  </div>
</div>

<button on:click={register} class="btn primary">Register</button>

<p class="switch-link">Already have an account? <button on:click={switchToLogin} class="link">Login</button></p>

{#if msg}
  <p class="msg">{msg}</p>
{/if}

<style>
  h2 {
    margin-bottom: 30px;
    color: #333;
    font-size: 1.8rem;
  }

  .form-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    margin-bottom: 30px;
  }

  .form-group {
    margin-bottom: 0;
  }

  .full-width {
    grid-column: 1 / -1;
  }

  .input {
    width: 100%;
    padding: 12px 16px;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    font-size: 16px;
    transition: border-color 0.3s ease;
    box-sizing: border-box;
  }

  .input:focus {
    outline: none;
    border-color: #667eea;
  }

  .textarea {
    resize: vertical;
    min-height: 80px;
  }

  .file {
    padding: 8px;
  }

  .btn {
    padding: 12px 24px;
    border: none;
    border-radius: 8px;
    font-size: 16px;
    cursor: pointer;
    transition: all 0.3s ease;
    margin-right: 10px;
  }

  .primary {
    background: #667eea;
    color: white;
  }

  .primary:hover {
    background: #5a6fd8;
    transform: translateY(-1px);
  }

  .switch-link {
    margin-top: 20px;
    text-align: center;
  }

  .link {
    background: none;
    border: none;
    color: #667eea;
    text-decoration: underline;
    cursor: pointer;
    font-size: 16px;
  }

  .link:hover {
    color: #5a6fd8;
  }

  .msg {
    margin-top: 20px;
    padding: 10px;
    border-radius: 6px;
    text-align: center;
    font-weight: 500;
    background: #e8f5e8;
    color: #2e7d32;
    border: 1px solid #c8e6c9;
  }

  @media (max-width: 600px) {
    .form-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
