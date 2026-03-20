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
  import Chat from "./pages/Chat.svelte";

  let page = "register";
  let user = null;
  let activeGroupId = null;

  onMount(async () => {
    try {
      user = await api("/me");
      page = "feed";
    } catch (err) {
      page = "login";
    }
  });

  function handleLogin() { page = "feed"; }
  function handleRegister() { page = "login"; }
  function switchToLogin() { page = "login"; }
  function switchToRegister() { page = "register"; }
  function handleToProfile() { page = "profile"; }
  function handleToEditProfile() { page = "edit-profile"; }
  function handleToFeed() { page = "feed"; }
  function handlePageChange(target) { page = target; }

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
  {#if page !== "login" && page !== "register"}
    <header class="topbar">
      <div class="topbar-inner">
        <div class="brand">✦ Socials</div>

        <nav class="topnav">
          <button class="nav-btn" class:active={page === "feed"} on:click={handleToFeed}>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
              <path d="M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z"/>
            </svg>
            <span class="nav-label">Home</span>
          </button>
          <button class="nav-btn" class:active={page === "users"} on:click={() => handlePageChange("users")}>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
              <path d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"/>
            </svg>
            <span class="nav-label">Discover</span>
          </button>
          <button class="nav-btn" class:active={page === "groups" || page === "group-detail"} on:click={() => handlePageChange("groups")}>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
              <path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/>
            </svg>
            <span class="nav-label">Groups</span>
          </button>
          <button class="nav-btn" class:active={page === "chat"} on:click={() => handlePageChange("chat")}>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
              <path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"/>
            </svg>
            <span class="nav-label">Chat</span>
          </button>
          <button class="nav-btn" class:active={page === "profile" || page === "edit-profile"} on:click={handleToProfile}>
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
              <path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/>
            </svg>
            <span class="nav-label">Profile</span>
          </button>
        </nav>

        <button on:click={handleLogout} class="signout-btn">Sign out</button>
      </div>
    </header>
  {/if}

  <main class="content" class:auth={page === "login" || page === "register"} class:fullwidth={page === "chat"}>
    {#if page === "login"}
      <Login on:login={handleLogin} on:switchToRegister={switchToRegister} />
    {:else if page === "register"}
      <Register on:register={handleRegister} on:switchToLogin={switchToLogin} />
    {:else if page === "profile"}
      <Profile on:logout={() => page = "login"} on:toFeed={handleToFeed} on:toEditProfile={handleToEditProfile} />
    {:else if page === "edit-profile"}
      <EditProfile on:toProfile={handleToProfile} on:profileUpdated={handleToProfile} />
    {:else if page === "feed"}
      <Feed on:toProfile={handleToProfile} />
    {:else if page === "users"}
      <Users on:back={handleToFeed} on:logout={() => page = "login"} />
    {:else if page === "groups"}
      <Groups on:back={handleToFeed} on:openGroup={(e) => { activeGroupId = e.detail; page = "group-detail"; }} />
    {:else if page === "group-detail"}
      <GroupDetail groupId={activeGroupId} on:back={() => { page = "groups"; activeGroupId = null; }} />
    {:else if page === "chat"}
      <Chat />
    {:else}
      <p>Unknown page</p>
    {/if}
  </main>
</div>

<style>
  :global(body) {
    margin: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
    background: #f7f9fa;
    min-height: 100vh;
    color: #0f1419;
  }

  .app {
    min-height: 100vh;
  }

  /* ---- Topbar ---- */
  .topbar {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 100;
    background: rgba(255, 255, 255, 0.95);
    backdrop-filter: blur(10px);
    border-bottom: 1px solid #e7ecf0;
    height: 56px;
  }

  .topbar-inner {
    max-width: 900px;
    margin: 0 auto;
    padding: 0 20px;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .brand {
    font-size: 1.35rem;
    font-weight: 800;
    color: #1d9bf0;
    letter-spacing: -0.5px;
    white-space: nowrap;
    flex-shrink: 0;
  }

  .topnav {
    display: flex;
    gap: 2px;
    flex: 1;
    justify-content: center;
  }

  .nav-btn {
    display: flex;
    align-items: center;
    gap: 7px;
    padding: 8px 16px;
    background: none;
    border: none;
    border-radius: 999px;
    font-size: 15px;
    font-weight: 500;
    color: #536471;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
    width: auto;
  }

  .nav-btn:hover {
    background: #e8f5fd;
    color: #1d9bf0;
    transform: none;
  }

  .nav-btn.active {
    color: #1d9bf0;
    font-weight: 700;
  }

  .signout-btn {
    padding: 7px 18px;
    border: 1.5px solid #1d9bf0;
    background: none;
    color: #1d9bf0;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    white-space: nowrap;
    flex-shrink: 0;
    width: auto;
  }

  .signout-btn:hover {
    background: #e8f5fd;
    transform: none;
  }

  /* ---- Content ---- */
  .content {
    max-width: 700px;
    margin: 0 auto;
    padding: 72px 16px 40px;
  }

  .content.fullwidth {
    max-width: 100%;
    padding: 64px 0 0;
  }

  .content.auth {
    padding: 0;
    max-width: 100%;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  /* ---- Responsive ---- */
  @media (max-width: 600px) {
    .nav-label { display: none; }
    .nav-btn { padding: 8px 10px; }
    .topbar-inner { padding: 0 10px; }
    .brand { font-size: 1.1rem; }
    .content { padding: 64px 10px 32px; }
  }
</style>
