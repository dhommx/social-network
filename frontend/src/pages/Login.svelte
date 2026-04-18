<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  let emailOrNickname = "";
  let password = "";
  let msg = "";
  let isSubmitting = false;

  async function login() {
    if (!emailOrNickname.trim() || !password.trim()) {
      msg = "Enter your account and password.";
      return;
    }

    isSubmitting = true;
    msg = "";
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
    } finally {
      isSubmitting = false;
    }
  }

  function switchToRegister() {
    dispatch('switchToRegister');
  }
</script>

<div class="auth-wrap">
  <section class="auth-shell">
    <aside class="auth-brand-panel">
      <p class="eyebrow">Welcome back</p>
      <h1>Social Network</h1>
      <p class="brand-copy">Sign in to your account to access your feed, groups, and messages.</p>
      <div class="brand-quote">
        "Stay connected with your community."
      </div>
    </aside>

    <div class="auth-card">
      <div class="logo">✦</div>
      <h2>Login</h2>

      <form class="fields" on:submit|preventDefault={login}>
        <input type="text" placeholder="Email or username" bind:value={emailOrNickname} class="field" autocomplete="username" />
        <input type="password" placeholder="Password" bind:value={password} class="field" autocomplete="current-password" />
        <button type="submit" class="btn-primary" disabled={isSubmitting}>
          {isSubmitting ? "Signing in..." : "Sign in"}
        </button>
      </form>

      {#if msg}
        <p class="msg" role="status" aria-live="polite">{msg}</p>
      {/if}

      <div class="divider">Don't have an account?</div>

      <button type="button" on:click={switchToRegister} class="btn-outline">Create account</button>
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
    grid-template-columns: 1fr 0.95fr;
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
    padding: 44px 40px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 14px;
  }

  .eyebrow {
    margin: 0;
    color: #9AA4AF;
    font-size: 11px;
    letter-spacing: 0.16em;
    text-transform: uppercase;
  }

  .auth-brand-panel h1 {
    font-size: clamp(2.2rem, 3.1vw, 3.6rem);
    line-height: 0.95;
    text-transform: uppercase;
    color: #ebf5ff;
  }

  .brand-copy {
    margin: 0;
    color: var(--muted);
    max-width: 42ch;
    font-size: 14px;
  }

  .brand-quote {
    border-left: 2px solid rgba(59, 130, 246, 0.5);
    padding-left: 12px;
    color: #b7cee2;
    font-size: 13px;
    font-style: italic;
    max-width: 40ch;
  }

  .auth-card {
    padding: 36px 34px;
    width: 100%;
    max-width: 500px;
    min-width: 380px;
    justify-self: stretch;
  }

  .logo {
    width: 44px;
    height: 44px;
    border-radius: 12px;
    border: 1px solid rgba(59, 130, 246, 0.5);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 16px;
    text-shadow: 0 0 10px rgba(59, 130, 246, 0.45);
  }

  h2 {
    margin: 0 0 18px 0;
    font-size: 2.05rem;
    color: #E6EDF3;
    text-transform: uppercase;
  }

  .fields {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 20px;
  }

  .fields :global(button) {
    margin-top: 4px;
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
    background: rgba(255, 95, 103, 0.14);
    border: 1px solid rgba(255, 95, 103, 0.4);
    color: #ffb5ba;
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
      padding: 30px 24px;
    }

    .auth-card {
      justify-self: stretch;
      max-width: none;
      min-width: 0;
      padding: 24px 20px;
    }
  }
</style>