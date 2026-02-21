<script>
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";
  import Feed from "./pages/Feed.svelte";
  let page = "register";

  function handleLogin() {
    page = "feed";
  }

  function handleRegister() {
    page = "login";
  }

  function switchToLogin() {
    page = "login";
  }

  function switchToRegister() {
    page = "register";
  }

  function handleToProfile() {
    page = "profile";
  }

  function handleToFeed() {
    page = "feed";
  }
</script>

<div class="app">
  <h1>🌐 Social Network</h1>

  <div class="card">
    {#if page === "login"}
      <Login on:login={handleLogin} on:switchToRegister={switchToRegister} />
    {:else if page === "register"}
      <Register on:register={handleRegister} on:switchToLogin={switchToLogin} />
    {:else if page === "profile"}
      <Profile on:logout={() => page = "login"} on:toFeed={handleToFeed} />
    {:else if page === "feed"}
      <Feed on:toProfile={handleToProfile} />
    {:else}
      <p>Unknown page</p>
    {/if}
  </div>
</div>

<style>
  :global(body) {
    margin: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    min-height: 100vh;
    color: #333;
  }

  .app {
    max-width: 800px;
    margin: 0 auto;
    padding: 20px;
  }

  h1 {
    color: white;
    text-align: center;
    margin-bottom: 30px;
    font-size: 2.5rem;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
  }

  .card {
    background: white;
    padding: 40px;
    border-radius: 16px;
    box-shadow: 0 20px 40px rgba(0,0,0,0.1);
    margin-bottom: 20px;
  }

  /* Responsive */
  @media (max-width: 600px) {
    .app {
      padding: 10px;
    }
    .card {
      padding: 20px;
    }
    h1 {
      font-size: 2rem;
    }
  }
</style>
