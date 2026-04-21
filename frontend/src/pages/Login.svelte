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
    width: min(1100px, 100%);
    display: grid;
    grid-template-columns: 1fr 0.95fr;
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
    padding: 48px 44px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 16px;
    position: relative;
    overflow: hidden;
  }

  .auth-brand-panel::before {
    content: '';
    position: absolute;
    top: -40%;
    right: -20%;
    width: 60%;
    height: 80%;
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
    font-size: clamp(2.4rem, 3.2vw, 3.8rem);
    line-height: 0.94;
    text-transform: uppercase;
    color: var(--text);
    letter-spacing: -0.01em;
  }

  .brand-copy {
    margin: 0;
    color: var(--muted);
    max-width: 42ch;
    font-size: 14px;
    line-height: 1.6;
  }

  .brand-quote {
    border-left: 2px solid var(--primary-border);
    padding-left: 14px;
    color: var(--text-2);
    font-size: 13px;
    font-style: italic;
    max-width: 40ch;
    line-height: 1.6;
  }

  .auth-card {
    padding: 40px 36px;
    width: 100%;
    max-width: 500px;
    min-width: 360px;
    justify-self: stretch;
  }

  .logo {
    width: 44px;
    height: 44px;
    border-radius: 13px;
    border: 1.5px solid var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 18px;
    font-size: 18px;
    text-shadow: var(--shadow-neon);
  }

  h2 {
    margin: 0 0 20px;
    font-size: 2rem;
    color: var(--text);
    text-transform: uppercase;
    letter-spacing: -0.01em;
  }

  .fields {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 20px;
  }

  .field {
    background: var(--input-bg);
    border: 1.5px solid var(--input-border);
    color: var(--text);
    font-size: 14px;
    padding: 12px 14px;
    border-radius: 13px;
  }

  .field:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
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
    background: var(--danger-subtle);
    border: 1px solid rgba(244, 63, 94, 0.3);
    color: var(--danger);
    border-radius: 10px;
    font-size: 13px;
    font-weight: 500;
    margin: 0 0 14px;
  }

  @media (max-width: 900px) {
    .auth-shell {
      grid-template-columns: 1fr;
      gap: 14px;
    }

    .auth-brand-panel {
      padding: 32px 26px;
    }

    .auth-card {
      justify-self: stretch;
      max-width: none;
      min-width: 0;
      padding: 26px 22px;
    }
  }
</style>