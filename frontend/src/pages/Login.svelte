<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let email = "";
  let password = "";
  let msg = "";

  async function login() {
    try {
      const res = await api("/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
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

<h2>Login</h2>

<div class="form-group">
  <input type="email" placeholder="Email" bind:value={email} class="input" />
</div>
<div class="form-group">
  <input type="password" placeholder="Password" bind:value={password} class="input" />
</div>

<button on:click={login} class="btn primary">Login</button>

<p class="switch-link">Don't have an account? <button on:click={switchToRegister} class="link">Register</button></p>

{#if msg}
  <p class="msg">{msg}</p>
{/if}

<style>
  h2 {
    margin-bottom: 30px;
    color: #333;
    font-size: 1.8rem;
  }

  .form-group {
    margin-bottom: 20px;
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
  }

  .msg {
    background: #e8f5e8;
    color: #2e7d32;
    border: 1px solid #c8e6c9;
  }
</style>
