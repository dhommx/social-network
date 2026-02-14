<script>
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";

  let page = "login";
</script>

<div class="app">
  <h1>🌐 Social Network</h1>

  <nav>
    <button class:selected={page==="login"} on:click={()=> page="login"}>Login</button>
    <button class:selected={page==="register"} on:click={()=> page="register"}>Register</button>
    <button class:selected={page==="profile"} on:click={()=> page="profile"}>Profile</button>
  </nav>

  <div class="card">
    {#if page === "login"}
      <Login />
    {:else if page === "register"}
      <Register />
    {:else}
      <Profile />
    {/if}
  </div>
</div>

<style>
  .app {
    max-width: 500px;
    margin: 50px auto;
    text-align: center;
  }

  nav {
    display: flex;
    gap: 10px;
    justify-content: center;
    margin-bottom: 20px;
  }

  nav button.selected {
    background: #646cff;
    color: white;
  }

  .card {
    background: white;
    padding: 30px;
    border-radius: 12px;
    box-shadow: 0 10px 30px rgba(0,0,0,0.1);
  }
</style>
