<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let emailOrNickname = "";
  let password = "";
  let msg = "";

  async function login() {
    try {
      const res = await api("/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify({ emailOrNickname, password }),
      });

      msg = res.message;
      dispatch('login');
    } catch (e) {
      msg = e.message;
    }
  }

  function switchToRegister() {
    dispatch('switchToRegister');
  }
</script>

<div class="auth-wrap">
  <div class="auth-card">
    <div class="logo">✦</div>
    <h1>Sign in to Socials</h1>

    <div class="fields">
      <input type="text" placeholder="Email or nickname" bind:value={emailOrNickname} class="field" />
      <input type="password" placeholder="Password" bind:value={password} class="field" />
    </div>

    <button on:click={login} class="btn-primary">Sign In</button>

    {#if msg}
      <p class="msg">{msg}</p>
    {/if}

    <div class="divider">New to Socials?</div>

    <button on:click={switchToRegister} class="btn-outline">Create account</button>
  </div>
</div>

<style>
  .auth-wrap {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
  }

  .auth-card {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 48px 40px 36px;
    width: 100%;
    max-width: 400px;
    box-shadow: 0 4px 24px rgba(0, 0, 0, 0.06);
  }

  .logo {
    font-size: 2.8rem;
    text-align: center;
    margin-bottom: 18px;
    color: #1d9bf0;
  }

  h1 {
    margin: 0 0 28px 0;
    font-size: 1.6rem;
    font-weight: 800;
    color: #0f1419;
    text-align: center;
  }

  .fields {
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-bottom: 20px;
  }

  .field {
    width: 100%;
    padding: 14px 16px;
    border: 1.5px solid #e7ecf0;
    border-radius: 8px;
    font-size: 16px;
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
    background: #fde8e8;
    color: #c0392b;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    text-align: center;
    margin: 0 0 16px 0;
  }
</style>