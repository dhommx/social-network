<script>
  import { onMount } from "svelte";
  import { api } from "./api";
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";
  import EditProfile from "./pages/EditProfile.svelte";
  import Feed from "./pages/Feed.svelte";
  import Users from "./pages/users.svelte";
  import Groups from "./pages/Groups.svelte";
  import GroupDetail from "./pages/GroupDetail.svelte";

  let page = "register";
  let user = null; // will hold current user if session exists
  let activeGroupId = null;

  onMount(async () => {
    try {
      user = await api("/me");
      page = "feed"; // automatically show feed when logged in
    } catch (err) {
      page = "login";
    }
  });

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

  function handleToEditProfile() {
    page = "edit-profile";
  }

  function handleToFeed() {
    page = "feed";
  }

  function handlePageChange(target) {
    page = target;
  }

  async function handleLogout() {
    try {
      await api("/logout");
    } catch (err) {
      console.error("Logout error:", err);
    }
    user = null;
    page = "login";
  }
</script>

<div class="app">
  <div class="top-nav">
    <h1>🌐 Social Network</h1>
    {#if page !== "login" && page !== "register"}
      <button on:click={handleLogout} class="logout-btn">Logout</button>
    {/if}
  </div>

  <div class="card">
   
    {#if page === "login"}
      <Login on:login={handleLogin} on:switchToRegister={switchToRegister} />
    {:else if page === "register"}
      <Register on:register={handleRegister} on:switchToLogin={switchToLogin} />
    {:else if page === "profile"}
      <Profile on:logout={() => page = "login"} on:toFeed={handleToFeed} on:toEditProfile={handleToEditProfile} />
    {:else if page === "edit-profile"}
      <EditProfile on:toProfile={handleToProfile} on:profileUpdated={handleToProfile} />
    {:else if page === "feed"}
      <div class="nav-buttons" style="margin-bottom: 20px;">
        <button on:click={() => handlePageChange("users")}>Discover</button>
        <button on:click={() => handlePageChange("groups")}>Groups</button>
      </div>
      <Feed on:toProfile={handleToProfile} />
    {:else if page === "users"}
      <Users on:back={handleToFeed} on:logout={() => page = "login"} />
    {:else if page === "groups"}
      <Groups on:back={handleToFeed} on:openGroup={(e) => { activeGroupId = e.detail; page = "group-detail"; }} />
    {:else if page === "group-detail"}
      <GroupDetail groupId={activeGroupId} on:back={() => { page = "groups"; activeGroupId = null; }} />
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

  .top-nav {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 30px;
  }

  h1 {
    color: white;
    flex: 1;
    text-align: center;
    margin: 0;
    font-size: 2.5rem;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
  }

  .logout-btn {
    background: rgba(255, 255, 255, 0.2);
    color: white;
    border: 2px solid white;
    padding: 8px 16px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.3s ease;
  }

  .logout-btn:hover {
    background: rgba(255, 255, 255, 0.3);
    transform: translateY(-1px);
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
