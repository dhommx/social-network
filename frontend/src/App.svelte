<script>
  import { onMount, onDestroy } from "svelte";
  import { api } from "./api";
  import { initWS, destroyWS, onWS } from "./ws.js";
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";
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
  let theme = "dark";

  $: unreadCount = notifications.filter(n => !n.isRead).length;
  $: pageTitle = page === "feed" ? "Feed" : page === "users" ? "Discover" : page === "groups" ? "Groups" : page === "group-detail" ? "Group" : page === "chat" ? "Messages" : page === "profile" || page === "edit-profile" ? "Profile" : page === "other-profile" ? "User Profile" : "Home";
  $: pageSubtitle = page === "feed" ? "Your latest updates and conversations" : page === "users" ? "Find people and grow your network" : page === "groups" ? "Create and manage communities" : page === "group-detail" ? "Group activity and members" : page === "chat" ? "Direct messages and real-time chat" : page === "profile" || page === "edit-profile" ? "Your profile and account overview" : page === "other-profile" ? "View user details and posts" : "SocialNet";

  function applyTheme(nextTheme) {
    theme = nextTheme === "light" ? "light" : "dark";
    document.body.classList.toggle("theme-light", theme === "light");
    localStorage.setItem("socialnet-theme", theme);
  }

  function toggleTheme() {
    applyTheme(theme === "dark" ? "light" : "dark");
  }

  onMount(async () => {
    const savedTheme = localStorage.getItem("socialnet-theme");
    const systemTheme = window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";
    applyTheme(savedTheme || systemTheme);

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
  function handleToEditProfile() { page = "profile"; }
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
  {#if page === "login" || page === "register"}
    <main class="content auth">
      {#if page === "login"}
        <Login on:login={handleLogin} on:switchToRegister={switchToRegister} />
      {:else}
        <Register on:register={handleRegister} on:switchToLogin={switchToLogin} />
      {/if}
    </main>
  {:else}
    <div class="shell">
      <aside class="leftnav">
        <div class="leftnav-top">
          <button class="brand" on:click={handleToFeed}>SocialNet</button>

          <nav class="side-links">
            <button class="side-link" class:active={page === "feed"} on:click={handleToFeed}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z"/></svg>
              <span>Feed</span>
            </button>
            <button class="side-link" class:active={page === "users"} on:click={() => handlePageChange("users")}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"/></svg>
              <span>Discover</span>
            </button>
            <button class="side-link" class:active={page === "groups" || page === "group-detail"} on:click={() => handlePageChange("groups")}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
              <span>Groups</span>
            </button>
            <button class="side-link" class:active={page === "chat"} on:click={() => handlePageChange("chat")}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"/></svg>
              <span>Chat</span>
            </button>
            <button class="side-link" class:active={page === "profile" || page === "other-profile"} on:click={handleToProfile}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
              <span>Profile</span>
            </button>
          </nav>
        </div>

        <div class="leftnav-bottom">
          <button on:click={handleLogout} class="signout-btn">Sign out</button>
        </div>
      </aside>

      <section class="content-area">
        <div class="content-top">
          <div class="content-title-wrap">
            <h1>{pageTitle}</h1>
            <p>{pageSubtitle}</p>
          </div>

          <div class="content-actions">
            <button class="theme-top-btn" on:click={toggleTheme} aria-label="Toggle theme" title="Toggle theme">
              <span aria-hidden="true">{theme === "dark" ? "☀" : "🌙"}</span>
            </button>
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
          </div>
        </div>

        <main class="content" class:fullwidth={page === "chat"}>
          {#if page === "profile" || page === "edit-profile"}
            <Profile on:logout={() => page = "login"} on:toFeed={handleToFeed} on:toEditProfile={handleToEditProfile} />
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
      </section>
    </div>
  {/if}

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

  .shell {
    min-height: 100vh;
    display: grid;
    grid-template-columns: 220px 1fr;
  }

  .leftnav {
    position: sticky;
    top: 0;
    height: 100vh;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 16px 12px;
    border-right: 1px solid rgba(27, 47, 68, 0.95);
    background: rgba(6, 11, 18, 0.9);
    backdrop-filter: blur(8px);
  }

  .leftnav-top {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .brand {
    border: none;
    background: transparent;
    padding: 8px 10px;
    text-align: left;
    font-family: 'Rajdhani', sans-serif;
    font-size: 1.36rem;
    font-weight: 700;
    color: var(--primary);
    letter-spacing: 0.04em;
    text-transform: uppercase;
    text-shadow: 0 0 18px rgba(32, 227, 210, 0.24);
  }

  .side-links {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .side-link {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px 12px;
    background: transparent;
    border: none;
    border: 1px solid transparent;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 600;
    color: #8ea7c0;
    justify-content: flex-start;
    transition: background 0.2s, color 0.2s, border-color 0.2s;
  }

  .side-link:hover {
    background: rgba(32, 227, 210, 0.08);
    border-color: rgba(32, 227, 210, 0.28);
    color: var(--primary);
  }

  .side-link.active {
    color: var(--primary);
    font-weight: 700;
    background: rgba(32, 227, 210, 0.11);
    border-color: rgba(32, 227, 210, 0.4);
  }

  .leftnav-bottom {
    display: flex;
    padding: 8px 4px;
  }

  .signout-btn {
    padding: 8px 16px;
    border: 1.5px solid rgba(255, 95, 103, 0.6);
    background: rgba(12, 19, 30, 0.95);
    color: #ff9ea3;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 700;
    width: 100%;
    transition: background 0.2s, color 0.2s;
  }

  .signout-btn:hover {
    background: rgba(255, 95, 103, 0.12);
    color: #ffd5d8;
  }

  .content-area {
    min-width: 0;
    padding: 26px 24px 30px;
  }

  .content-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 14px;
  }

  .content-title-wrap h1 {
    margin: 0;
    font-size: 1.9rem;
    color: #eaf5ff;
    line-height: 1.1;
  }

  .content-title-wrap p {
    margin: 4px 0 0;
    color: #6f88a4;
    text-transform: uppercase;
    letter-spacing: 0.09em;
    font-size: 11px;
    font-weight: 600;
  }

  .content-actions {
    position: relative;
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .theme-top-btn {
    height: 42px;
    width: 42px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border-radius: 10px;
    border: 1px solid #2a4760;
    background: rgba(12, 19, 30, 0.8);
    color: #9fc0db;
    font-size: 0;
    font-weight: 700;
    transition: background 0.2s, border-color 0.2s, color 0.2s;
  }

  .theme-top-btn::before {
    content: "☀";
    font-size: 17px;
    line-height: 1;
  }

  .theme-top-btn:hover {
    border-color: rgba(32, 227, 210, 0.4);
    color: var(--primary);
    background: rgba(32, 227, 210, 0.08);
  }

  /* ---- Notifications ---- */
  .notif-wrapper {
    position: relative;
  }

  .notif-btn {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 42px;
    height: 42px;
    border: 1px solid #274257;
    background: rgba(12, 19, 30, 0.8);
    color: #8ea7c0;
    border-radius: 10px;
    cursor: pointer;
    transition: background 0.15s, color 0.15s, border-color 0.15s;
  }

  .notif-btn:hover {
    background: rgba(32, 227, 210, 0.1);
    border-color: rgba(32, 227, 210, 0.35);
    color: var(--primary);
  }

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
    width: 100%;
    max-width: 1480px;
    padding: 8px 0 24px;
    animation: rise-in 420ms ease-out;
  }

  .content.fullwidth {
    max-width: 100%;
    padding-top: 8px;
  }

  .content.auth {
    padding: 0;
    max-width: 100%;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  :global(body.theme-light) .leftnav {
    background: rgba(248, 253, 255, 0.9);
    border-right: 1px solid #cbdbef;
  }

  :global(body.theme-light) .brand {
    color: #0ea5a0;
    text-shadow: 0 0 0 transparent;
  }

  :global(body.theme-light) .side-link {
    color: #365473;
  }

  :global(body.theme-light) .side-link.active {
    color: #0b8e89;
    background: rgba(14, 165, 160, 0.12);
    border-color: rgba(14, 165, 160, 0.36);
  }

  :global(body.theme-light) .signout-btn {
    background: #fff7f8;
    border-color: rgba(216, 75, 98, 0.4);
    color: #b13a52;
  }

  :global(body.theme-light) .content-title-wrap h1 {
    color: #173654;
  }

  :global(body.theme-light) .content-title-wrap p {
    color: #4f6e8f;
  }

  :global(body.theme-light) .notif-btn {
    background: #f7fbff;
    border-color: #c3d5eb;
    color: #3f5e80;
  }

  :global(body.theme-light) .theme-top-btn {
    background: #f7fbff;
    border-color: #c3d5eb;
    color: #2f4f70;
  }

  :global(body.theme-light) .theme-top-btn::before {
    content: "🌙";
  }

  :global(body.theme-light) .notif-dropdown {
    background: #ffffff;
    border-color: #c3d5eb;
  }

  :global(body.theme-light) .notif-header {
    border-bottom: 1px solid #d7e4f3;
    color: #173654;
  }

  :global(body.theme-light) .notif-msg {
    color: #173654;
  }

  :global(body.theme-light) .notif-item {
    border-bottom: 1px solid #e3ebf5;
  }

  :global(body.theme-light) .notif-item:hover {
    background: #f4f9ff;
  }

  /* ---- Responsive ---- */
  @media (max-width: 980px) {
    .shell {
      grid-template-columns: 84px 1fr;
    }

    .leftnav {
      padding: 14px 8px;
    }

    .brand {
      font-size: 0;
      line-height: 1;
      text-align: center;
    }

    .brand::before {
      content: "SN";
      font-size: 1rem;
    }

    .side-link {
      justify-content: center;
      padding: 11px 8px;
    }

    .side-link span {
      display: none;
    }

    .content-area {
      padding: 20px 14px 26px;
    }

    .content-title-wrap h1 {
      font-size: 1.5rem;
    }

    .notif-dropdown {
      right: 0;
      width: min(90vw, 340px);
    }
  }

  @media (max-width: 680px) {
    .shell {
      grid-template-columns: 1fr;
    }

    .leftnav {
      position: static;
      height: auto;
      border-right: none;
      border-bottom: 1px solid rgba(27, 47, 68, 0.95);
      padding: 10px;
    }

    .leftnav-top {
      gap: 8px;
    }

    .brand {
      font-size: 1.05rem;
      text-align: left;
    }

    .brand::before {
      content: "";
      font-size: 0;
    }

    .side-links {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }

    .side-link {
      justify-content: center;
      padding: 9px;
    }

    .leftnav-bottom {
      padding: 0;
      margin-top: 8px;
    }

    .content-top {
      align-items: center;
    }

    .content-title-wrap p {
      display: none;
    }
  }
</style>
