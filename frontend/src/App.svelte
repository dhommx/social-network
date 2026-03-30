<script>
  import { onMount, onDestroy } from "svelte";
  import { api } from "./api";
  import { initWS, destroyWS, onWS } from "./ws.js";
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";
  import EditProfile from "./pages/EditProfile.svelte";
  import Feed from "./pages/Feed.svelte";
  import Users from "./pages/users.svelte";
  import Groups from "./pages/Groups.svelte";
  import GroupDetail from "./pages/GroupDetail.svelte";
  import Chat from "./pages/Chat.svelte";
  import OtherProfile from "./pages/OtherProfile.svelte";

  let page = "register";
  let user = null;
  let activeGroupId = null;
  let viewingUserId = null;

  // Notifications
  let notifications = [];
  let showNotifs = false;

  $: unreadCount = notifications.filter(n => !n.isRead).length;

  onMount(async () => {
    try {
      user = await api("/me");
      page = "feed";
      loadNotifications();
      startWS();
    } catch (err) {
      page = "login";
    }
  });

  onDestroy(() => destroyWS());

  function startWS() {
    initWS();
    onWS("app-notifs", (data) => {
      if (data.type === "notification") {
        notifications = [{ ...data, isRead: false }, ...notifications];
      }
    });
  }

  async function loadNotifications() {
    try {
      notifications = await api("/notifications");
    } catch {}
  }

  async function toggleNotifs() {
    showNotifs = !showNotifs;
    if (showNotifs && unreadCount > 0) {
      await api("/notifications/read", { method: "POST" });
      notifications = notifications.map(n => ({ ...n, isRead: true }));
    }
  }

  function closeNotifs(e) {
    if (showNotifs && !e.target.closest(".notif-wrapper")) {
      showNotifs = false;
    }
  }

  function notifIcon(type) {
    if (type === "follow_request") return "👤";
    if (type === "group_invite") return "✉️";
    if (type === "group_join_request") return "🚪";
    if (type === "group_event") return "📅";
    return "🔔";
  }

  function handleLogin() { page = "feed"; loadNotifications(); startWS(); }
  function handleRegister() { page = "login"; }
  function switchToLogin() { page = "login"; }
  function switchToRegister() { page = "register"; }
  function handleToProfile() { page = "profile"; }
  function handleToEditProfile() { page = "edit-profile"; }
  function handleToFeed() { page = "feed"; }
  function handlePageChange(target) { page = target; }

  function handleViewProfile(userId) {
    viewingUserId = userId;
    page = "other-profile";
  }

  function handleBackFromProfile() {
    viewingUserId = null;
    page = "users";
  }

  async function handleLogout() {
    destroyWS();
    try { await api("/logout"); } catch {}
    user = null;
    notifications = [];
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

        <div class="notif-wrapper">
          <button class="notif-btn" on:click={toggleNotifs} aria-label="Notifications">
            <svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor">
              <path d="M12 22c1.1 0 2-.9 2-2h-4a2 2 0 002 2zm6-6V11c0-3.07-1.64-5.64-4.5-6.32V4a1.5 1.5 0 00-3 0v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z"/>
            </svg>
            {#if unreadCount > 0}
              <span class="badge">{unreadCount > 9 ? "9+" : unreadCount}</span>
            {/if}
          </button>

          {#if showNotifs}
            <div class="notif-dropdown">
              <div class="notif-header">
                <span>Notifications</span>
                {#if unreadCount === 0}<span class="all-read">All caught up ✓</span>{/if}
              </div>
              <div class="notif-list">
                {#if notifications.length === 0}
                  <div class="notif-empty">No notifications yet</div>
                {:else}
                  {#each notifications as n}
                    <div class="notif-item" class:unread={!n.isRead}>
                      <span class="notif-icon">{notifIcon(n.notifType || n.type)}</span>
                      <div class="notif-body">
                        <p class="notif-msg">{n.message}</p>
                        <span class="notif-time">{n.createdAt}</span>
                      </div>
                    </div>
                  {/each}
                {/if}
              </div>
            </div>
          {/if}
        </div>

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
      <Users on:back={handleToFeed} on:viewProfile={(e) => handleViewProfile(e.detail)} on:logout={() => page = "login"} />
    {:else if page === "other-profile"}
      <OtherProfile userId={viewingUserId} on:back={handleBackFromProfile} />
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

<svelte:window on:click={closeNotifs} />

<style>
  :global(body) {
    margin: 0;
    font-family: 'Sora', 'Segoe UI', sans-serif;
    background: var(--bg);
    min-height: 100vh;
    color: var(--text);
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
    background: rgba(7, 12, 20, 0.78);
    backdrop-filter: blur(12px);
    border-bottom: 1px solid rgba(27, 47, 68, 0.95);
    height: 64px;
  }

  .topbar-inner {
    max-width: 1300px;
    margin: 0 auto;
    padding: 0 18px;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }

  .brand {
    font-family: 'Rajdhani', sans-serif;
    font-size: 1.42rem;
    font-weight: 700;
    color: var(--primary);
    letter-spacing: 0.04em;
    white-space: nowrap;
    flex-shrink: 0;
    text-transform: uppercase;
    text-shadow: 0 0 18px rgba(32, 227, 210, 0.24);
  }

  .topnav {
    display: flex;
    gap: 4px;
    flex: 1;
    justify-content: center;
    min-width: 0;
  }

  .nav-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 14px;
    background: none;
    border: none;
    border: 1px solid transparent;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 600;
    color: #8ea7c0;
    cursor: pointer;
    transition: background 0.2s, color 0.2s, transform 0.2s;
    width: auto;
    white-space: nowrap;
  }

  .nav-btn:hover {
    background: rgba(32, 227, 210, 0.08);
    border-color: rgba(32, 227, 210, 0.28);
    color: var(--primary);
  }

  .nav-btn.active {
    color: var(--primary);
    font-weight: 700;
    background: rgba(32, 227, 210, 0.11);
    border-color: rgba(32, 227, 210, 0.4);
  }

  .signout-btn {
    padding: 8px 16px;
    border: 1.5px solid rgba(255, 95, 103, 0.6);
    background: rgba(12, 19, 30, 0.95);
    color: #ff9ea3;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.2s, color 0.2s, transform 0.2s;
    white-space: nowrap;
    flex-shrink: 0;
    width: auto;
  }

  .signout-btn:hover {
    background: rgba(255, 95, 103, 0.12);
    color: #ffd5d8;
  }

  /* ---- Notifications ---- */
  .notif-wrapper {
    position: relative;
    flex-shrink: 0;
  }

  .notif-btn {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 38px;
    border: none;
    background: none;
    color: #8ea7c0;
    border-radius: 50%;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
  }

  .notif-btn:hover { background: rgba(32, 227, 210, 0.1); color: var(--primary); }

  .badge {
    position: absolute;
    top: 2px;
    right: 2px;
    background: var(--danger);
    color: #fff;
    font-size: 10px;
    font-weight: 700;
    min-width: 16px;
    height: 16px;
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 3px;
    line-height: 1;
  }

  .notif-dropdown {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    width: 340px;
    background: rgba(10, 16, 25, 0.98);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-lg);
    z-index: 200;
    overflow: hidden;
  }

  .notif-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 16px 10px;
    font-weight: 700;
    font-size: 16px;
    border-bottom: 1px solid #1a2a3a;
  }

  .all-read { font-size: 12px; color: var(--primary); font-weight: 600; }

  .notif-list { max-height: 380px; overflow-y: auto; }

  .notif-empty {
    padding: 28px 16px;
    text-align: center;
    color: var(--muted);
    font-size: 14px;
  }

  .notif-item {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 12px 16px;
    border-bottom: 1px solid #142434;
    transition: background 0.1s;
    cursor: default;
  }

  .notif-item:last-child { border-bottom: none; }
  .notif-item:hover { background: rgba(14, 28, 43, 0.9); }
  .notif-item.unread { background: rgba(20, 44, 60, 0.5); }
  .notif-item.unread:hover { background: rgba(25, 56, 77, 0.62); }

  .notif-icon { font-size: 20px; flex-shrink: 0; margin-top: 1px; }

  .notif-body { flex: 1; min-width: 0; }

  .notif-msg {
    margin: 0 0 3px;
    font-size: 14px;
    color: var(--text);
    line-height: 1.4;
  }

  .notif-time { font-size: 12px; color: var(--muted); }

  /* ---- Content ---- */
  .content {
    max-width: 1300px;
    margin: 0 auto;
    padding: 86px 18px 42px;
    animation: rise-in 420ms ease-out;
  }

  .content.fullwidth {
    max-width: 100%;
    padding: 70px 0 0;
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
    .topbar {
      height: 60px;
    }

    .topbar-inner {
      padding: 0 10px;
      gap: 6px;
    }

    .brand {
      font-size: 1.08rem;
    }

    .nav-label { display: none; }

    .topnav {
      justify-content: flex-start;
      overflow-x: auto;
      scrollbar-width: none;
      padding-bottom: 2px;
    }

    .topnav::-webkit-scrollbar {
      display: none;
    }

    .nav-btn {
      padding: 8px 10px;
      flex: 0 0 auto;
    }

    .signout-btn {
      padding: 7px 12px;
      font-size: 13px;
    }

    .content { padding: 74px 10px 28px; }

    .notif-dropdown {
      right: -8px;
      width: min(92vw, 340px);
    }
  }
</style>
