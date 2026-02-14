<script>
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";

  let page = "login";
</script>

<h1>Social Network</h1>

<nav>
<button on:click={()=> page = "login"}>Login</button>
      <button on:click={() => page = "register"}>Register</button>
  <button on:click={() => page = "profile"}>Profile</button>
</nav>

{#if page === "login"}
  <Login />
{:else if page === "register"}
  <Register />
{:else}
  <Profile />
{/if}
