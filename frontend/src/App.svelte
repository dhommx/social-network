<script>
  import { onMount, onDestroy } from "svelte";
  import { api, fileUrl } from "./api";
  import { initWS, destroyWS, onWS } from "./ws.js";
  import Login from "./pages/Login.svelte";
  import Register from "./pages/Register.svelte";
  import Profile from "./pages/Profile.svelte";
  import Feed from "./pages/Feed.svelte";
  import NewPost from "./pages/NewPost.svelte";
  import Users from "./pages/users.svelte";
  import Groups from "./pages/Groups.svelte";
  import GroupDetail from "./pages/GroupDetail.svelte";
  import Chat from "./pages/Chat.svelte";
  import OtherProfile from "./pages/OtherProfile.svelte";
  import EditProfile from "./pages/EditProfile.svelte";

  let page = "register";
  let user = null;
  let activeGroupId = null;
  let viewingUserId = null;

  // Notifications
  let notifications = [];
  let showNotifs = false;
  let theme = "dark";
  let hasRestored = false;

  const NAV_KEY = "socialnet-nav";
  const ALLOWED_PAGES = new Set([
    "feed",
    "new-post",
    "users",
    "groups",
    "group-detail",
    "chat",
    "profile",
    "other-profile",
    "settings",
    "edit-profile",
  ]);

  $: unreadCount = notifications.filter((n) => !n.isRead).length;
  $: pageTitle =
    page === "feed"
      ? "Feed"
      : page === "new-post"
        ? "New Post"
        : page === "users"
          ? "Search"
          : page === "groups"
            ? "Groups"
            : page === "group-detail"
              ? "Group"
              : page === "chat"
                ? "Chat"
                : page === "settings"
                  ? "Settings"
                  : page === "profile" || page === "edit-profile"
                    ? "Profile"
                    : page === "other-profile"
                      ? "User Profile"
                      : "Home";
  $: pageSubtitle =
    page === "feed"
      ? "Your latest updates and conversations"
      : page === "new-post"
        ? "Create a post with photos and videos"
        : page === "users"
          ? "Find people and grow your network"
          : page === "groups"
            ? "Create and manage communities"
            : page === "group-detail"
              ? "Group activity and members"
              : page === "chat"
                ? "Direct messages and real-time chat"
                : page === "settings"
                  ? "Manage your account settings"
                  : page === "profile" || page === "edit-profile"
                    ? "Your profile and account overview"
                    : page === "other-profile"
                      ? "View user details and posts"
                      : "SocialNet";

  function applyTheme(nextTheme) {
    theme = nextTheme === "light" ? "light" : "dark";
    document.body.classList.toggle("theme-light", theme === "light");
    localStorage.setItem("socialnet-theme", theme);
  }

  function toggleTheme() {
    applyTheme(theme === "dark" ? "light" : "dark");
  }
  function openNotification(n) {
    showNotifs = false;

    const type = n.notifType || n.type;
    const refId = n.refId;

    if (type === "follow_request") {
      if (refId) {
        viewingUserId = refId;
        page = "other-profile";
      } else {
        page = "users";
      }
      return;
    }

    if (
      type === "group_invite" ||
      type === "group_join_request" ||
      type === "group_event"
    ) {
      if (refId) {
        activeGroupId = refId;
        page = "group-detail";
      } else {
        page = "groups";
      }
      return;
    }

    page = "feed";
  }
  async function acceptFollow(n) {
    try {
      await api("/follow", {
        method: "POST",
        body: JSON.stringify({
          targetId: n.refId,
          action: "accept",
        }),
      });

      notifications = notifications.filter((x) => x.id !== n.id);
    } catch (e) {
      console.error(e);
    }
  }

  async function declineFollow(n) {
    try {
      await api("/follow", {
        method: "POST",
        body: JSON.stringify({
          targetId: n.refId,
          action: "decline",
        }),
      });

      notifications = notifications.filter((x) => x.id !== n.id);
    } catch (e) {
      console.error(e);
    }
  }
  function persistNav() {
    const state = {
      page,
      activeGroupId,
      viewingUserId,
    };
    try {
      localStorage.setItem(NAV_KEY, JSON.stringify(state));
    } catch {}
  }

  function restoreNav() {
    const raw = localStorage.getItem(NAV_KEY);
    if (!raw) return false;
    try {
      const state = JSON.parse(raw);
      if (!state || typeof state !== "object") return false;
      if (!ALLOWED_PAGES.has(state.page)) return false;

      if (state.page === "group-detail" && !state.activeGroupId) {
        page = "groups";
        activeGroupId = null;
        viewingUserId = null;
        return true;
      }

      if (state.page === "other-profile" && !state.viewingUserId) {
        page = "users";
        viewingUserId = null;
        activeGroupId = null;
        return true;
      }

      page = state.page;
      activeGroupId = state.activeGroupId ?? null;
      viewingUserId = state.viewingUserId ?? null;
      return true;
    } catch {
      return false;
    }
  }

  onMount(async () => {
    const savedTheme = localStorage.getItem("socialnet-theme");
    const systemTheme = window.matchMedia("(prefers-color-scheme: light)")
      .matches
      ? "light"
      : "dark";
    applyTheme(savedTheme || systemTheme);

    try {
      user = await api("/me");
      const restored = restoreNav();
      if (!restored) page = "feed";
      hasRestored = true;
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
      notifications = notifications.map((n) => ({ ...n, isRead: true }));
    }
  }

  function closeNotifs(e) {
    if (
      showNotifs &&
      !e.target.closest(".notif-wrapper") &&
      !e.target.closest(".notif-sidebar-btn")
    ) {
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

  async function handleLogin() {
    try {
      user = await api("/me");
    } catch {}
    const restored = restoreNav();
    if (!restored) page = "feed";
    hasRestored = true;
    loadNotifications();
    startWS();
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
    page = "settings";
  }
  function handleToFeed() {
    page = "feed";
  }
  function handlePageChange(target) {
    page = target;
  }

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
    try {
      await api("/logout");
    } catch {}
    user = null;
    notifications = [];
    localStorage.removeItem(NAV_KEY);
    page = "login";
  }

  $: if (hasRestored && page !== "login" && page !== "register") {
    persistNav();
  }
</script>

<div class="app">
  {#if page === "login" || page === "register"}
    <main class="content auth">
      {#if page === "login"}
        <Login on:login={handleLogin} on:switchToRegister={switchToRegister} />
      {:else}
        <Register
          on:register={handleRegister}
          on:switchToLogin={switchToLogin}
        />
      {/if}
    </main>
  {:else}
    <div class="shell">
      <aside class="leftnav">
        <div class="leftnav-top">
          <button class="brand" on:click={handleToFeed}>SocialNet</button>

          {#if user}
            <button class="user-card" on:click={handleToProfile}>
              <div class="user-avatar">
                {#if user.avatar}
                  <img src={fileUrl(user.avatar)} alt="Profile" />
                {:else}
                  {(user.nickname || user.firstName || "U")
                    .charAt(0)
                    .toUpperCase()}
                {/if}
              </div>

              <div class="user-meta">
                <strong>
                  {user.nickname ||
                    `${user.firstName || ""} ${user.lastName || ""}`.trim() ||
                    "User"}
                </strong>
                <span>View profile</span>
              </div>
            </button>
          {/if}

          <nav class="side-links">
            <button
              class="side-link"
              class:active={page === "feed"}
              on:click={handleToFeed}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path d="M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z" /></svg
              >
              <span>Feed</span>
            </button>
            <button
              class="side-link"
              class:active={page === "new-post"}
              on:click={() => handlePageChange("new-post")}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path d="M19 11H13V5h-2v6H5v2h6v6h2v-6h6z" /></svg
              >
              <span>New Post</span>
            </button>
            <button
              class="side-link"
              class:active={page === "users"}
              on:click={() => handlePageChange("users")}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path
                  d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
                /></svg
              >
              <span>Search</span>
            </button>
            <button
              class="side-link"
              class:active={page === "groups" || page === "group-detail"}
              on:click={() => handlePageChange("groups")}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path
                  d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"
                /></svg
              >
              <span>Groups</span>
            </button>
            <button
              class="side-link"
              class:active={page === "chat"}
              on:click={() => handlePageChange("chat")}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path
                  d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"
                /></svg
              >
              <span>Chat</span>
            </button>
            <button
              class="side-link"
              class:active={page === "profile" || page === "other-profile"}
              on:click={handleToProfile}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path
                  d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"
                /></svg
              >
              <span>Profile</span>
            </button>
            <button
              class="side-link"
              class:active={page === "settings" || page === "edit-profile"}
              on:click={() => handlePageChange("settings")}
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                fill="currentColor"
                ><path
                  d="M19.14,12.94a7.43,7.43,0,0,0,.05-.94,7.43,7.43,0,0,0-.05-.94l2.11-1.65a.5.5,0,0,0,.12-.64l-2-3.46a.5.5,0,0,0-.6-.22l-2.49,1a7.28,7.28,0,0,0-1.63-.94l-.38-2.65A.5.5,0,0,0,13.78,2H10.22a.5.5,0,0,0-.49.42L9.35,5.07a7.28,7.28,0,0,0-1.63.94l-2.49-1a.5.5,0,0,0-.6.22l-2,3.46a.5.5,0,0,0,.12.64l2.11,1.65a7.43,7.43,0,0,0-.05.94,7.43,7.43,0,0,0,.05.94L2.75,14.59a.5.5,0,0,0-.12.64l2,3.46a.5.5,0,0,0,.6.22l2.49-1a7.28,7.28,0,0,0,1.63.94l.38,2.65a.5.5,0,0,0,.49.42h3.56a.5.5,0,0,0,.49-.42l.38-2.65a7.28,7.28,0,0,0,1.63-.94l2.49,1a.5.5,0,0,0,.6-.22l2-3.46a.5.5,0,0,0-.12-.64ZM12,15.5A3.5,3.5,0,1,1,15.5,12,3.5,3.5,0,0,1,12,15.5Z"
                /></svg
              >
              <span>Settings</span>
            </button>
          </nav>
        </div>

        <div class="leftnav-bottom">
          <button on:click={handleLogout} class="signout-btn">Sign out</button>
        </div>
      </aside>

      <section class="content-area">
        {#if page !== "settings"}
          <div class="content-top">
            <div class="content-title-wrap">
              <h1>{pageTitle}</h1>
              <p>{pageSubtitle}</p>
            </div>

            <div class="content-actions">
              <button
                class="theme-top-btn"
                on:click={toggleTheme}
                aria-label="Toggle theme"
                title="Toggle theme"
              >
                <span aria-hidden="true">{theme === "dark" ? "☀" : "🌙"}</span>
              </button>
              <div class="notif-wrapper">
                <button
                  class="notif-btn"
                  on:click={toggleNotifs}
                  aria-label="Notifications"
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="22"
                    height="22"
                    fill="currentColor"
                  >
                    <path
                      d="M12 22c1.1 0 2-.9 2-2h-4a2 2 0 002 2zm6-6V11c0-3.07-1.64-5.64-4.5-6.32V4a1.5 1.5 0 00-3 0v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z"
                    />
                  </svg>
                  {#if unreadCount > 0}
                    <span class="badge"
                      >{unreadCount > 9 ? "9+" : unreadCount}</span
                    >
                  {/if}
                </button>

                {#if showNotifs}
                  <div class="notif-dropdown">
                    <div class="notif-header">
                      <span>Notifications</span>
                      {#if unreadCount === 0}<span class="all-read"
                          >All caught up ✓</span
                        >{/if}
                    </div>
                    <div class="notif-list">
                      {#if notifications.length === 0}
                        <div class="notif-empty">No notifications yet</div>
                      {:else}
                        {#each notifications as n}
                          <!-- svelte-ignore a11y_click_events_have_key_events -->
                          <!-- svelte-ignore a11y_no_static_element_interactions -->
                          <div
                            class="notif-item"
                            class:unread={!n.isRead}
                            role="button"
                            tabindex="0"
                            on:click={() => openNotification(n)}
                            on:keydown={(e) =>
                              e.key === "Enter" && openNotification(n)}
                          >
                            <span class="notif-icon"
                              >{notifIcon(n.notifType || n.type)}</span
                            >

                            <div class="notif-body">
                              <p class="notif-msg">{n.message}</p>

                              {#if (n.notifType || n.type) === "follow_request"}
                                <div class="notif-actions">
                                  <button
                                    class="notif-accept"
                                    on:click|stopPropagation={() =>
                                      acceptFollow(n)}
                                  >
                                    Accept
                                  </button>

                                  <button
                                    class="notif-decline"
                                    on:click|stopPropagation={() =>
                                      declineFollow(n)}
                                  >
                                    Decline
                                  </button>
                                </div>
                              {/if}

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
        {/if}

        <main class="content" class:fullwidth={page === "chat"}>
          {#if page === "profile" || page === "edit-profile"}
            <Profile
              on:logout={() => (page = "login")}
              on:toFeed={handleToFeed}
              on:toEditProfile={handleToEditProfile}
              on:openProfile={(e) => handleViewProfile(e.detail.userId)}
            />
          {:else if page === "feed"}
            <Feed
              on:toProfile={handleToProfile}
              on:newPost={() => (page = "new-post")}
            />
          {:else if page === "new-post"}
            <NewPost on:created={() => (page = "feed")} />
          {:else if page === "users"}
            <Users
              on:back={handleToFeed}
              on:viewProfile={(e) => handleViewProfile(e.detail)}
              on:logout={() => (page = "login")}
            />
          {:else if page === "other-profile"}
            <OtherProfile
              userId={viewingUserId}
              on:back={handleBackFromProfile}
              on:openProfile={(e) => handleViewProfile(e.detail.userId)}
            />
          {:else if page === "groups"}
            <Groups
              on:back={handleToFeed}
              on:openGroup={(e) => {
                activeGroupId = e.detail;
                page = "group-detail";
              }}
            />
          {:else if page === "group-detail"}
            <GroupDetail
              groupId={activeGroupId}
              on:back={() => {
                page = "groups";
                activeGroupId = null;
              }}
            />
          {:else if page === "chat"}
            <Chat />
          {:else if page === "settings"}
            <EditProfile
              on:toProfile={() => (page = "profile")}
              on:profileUpdated={() => (page = "profile")}
            />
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
    font-family: "Inter", "Segoe UI", sans-serif;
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
    grid-template-columns: 236px 1fr;
  }

  .leftnav {
    position: sticky;
    top: 0;
    height: 100vh;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 16px 12px;
    border-right: 1px solid rgba(255, 255, 255, 0.06);
    background: linear-gradient(
      180deg,
      rgba(4, 7, 11, 1),
      rgba(4, 7, 11, 0.98)
    );
    box-shadow:
      inset -1px 0 0 rgba(255, 255, 255, 0.03),
      8px 0 26px rgba(0, 0, 0, 0.24);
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
    font-family: "Inter", "Segoe UI", sans-serif;
    font-size: 1.42rem;
    font-weight: 800;
    color: var(--primary);
    letter-spacing: 0.04em;
    text-transform: uppercase;
    text-shadow: 0 0 20px rgba(12, 194, 173, 0.34);
  }

  .side-links {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .side-link {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 11px 13px;
    background: transparent;
    border: none;
    border: 1px solid transparent;
    border-radius: 14px;
    font-size: 14px;
    font-weight: 600;
    color: #95a0ac;
    justify-content: flex-start;
    transition:
      background 0.24s ease,
      color 0.24s ease,
      border-color 0.24s ease,
      box-shadow 0.24s ease,
      transform 0.24s ease;
  }

  .side-link:hover {
    background: rgba(8, 15, 26, 0.85);
    border-color: rgba(255, 255, 255, 0.06);
    color: var(--primary);
    box-shadow: none;
    transform: translateY(-1px);
  }

  .side-link.active {
    color: var(--primary);
    font-weight: 700;
    background: rgba(7, 151, 133, 0.22);
    border-color: rgba(12, 194, 173, 0.26);
    box-shadow: 0 0 0 1px rgba(12, 194, 173, 0.14) inset;
  }

  .leftnav-bottom {
    display: flex;
    padding: 8px 4px;
  }

  .signout-btn {
    padding: 8px 16px;
    border: 1.5px solid rgba(255, 95, 103, 0.6);
    background: rgba(12, 19, 30, 0.76);
    color: #ef4444;
    border-radius: 10px;
    font-size: 14px;
    font-weight: 700;
    width: 100%;
    transition:
      background 0.2s,
      color 0.2s,
      box-shadow 0.2s;
  }

  .signout-btn:hover {
    background: rgba(255, 95, 103, 0.12);
    color: #fecaca;
    box-shadow: 0 0 0 1px rgba(255, 95, 103, 0.35) inset;
  }

  .content-area {
    min-width: 0;
    padding: 28px 28px 34px;
  }

  .content-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 10px;
    background: transparent;
    border: none;
    border-radius: 0;
    box-shadow: none;
    padding: 0;
  }

  .content-title-wrap h1 {
    margin: 0;
    font-size: 2rem;
    color: var(--text);
    line-height: 1.1;
  }

  .content-title-wrap p {
    margin: 4px 0 0;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.11em;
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
    border-radius: 12px;
    border: 1px solid rgba(12, 194, 173, 0.18);
    background: #060b12;
    color: var(--text);
    font-size: 16px;
    font-weight: 700;
    transition:
      background 0.2s,
      border-color 0.2s,
      color 0.2s;
  }

  .theme-top-btn:hover {
    border-color: rgba(12, 194, 173, 0.5);
    color: var(--primary);
    background: rgba(12, 194, 173, 0.12);
    box-shadow: var(--shadow-neon);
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
    border: 1px solid rgba(12, 194, 173, 0.18);
    background: #060b12;
    color: var(--muted);
    border-radius: 12px;
    cursor: pointer;
    transition:
      background 0.15s,
      color 0.15s,
      border-color 0.15s;
  }

  .notif-btn:hover {
    background: rgba(12, 194, 173, 0.12);
    border-color: rgba(12, 194, 173, 0.5);
    color: var(--primary);
    box-shadow: var(--shadow-neon);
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
    background: linear-gradient(
      180deg,
      rgba(11, 16, 24, 0.98),
      rgba(8, 12, 18, 0.98)
    );
    border: 1px solid rgba(255, 255, 255, 0.07);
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
    border-bottom: 1px solid rgba(255, 255, 255, 0.05);
  }

  .all-read {
    font-size: 12px;
    color: var(--primary);
    font-weight: 600;
  }

  .notif-list {
    max-height: 380px;
    overflow-y: auto;
  }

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

    width: 100%;
    padding: 12px 16px;

    border: none;
    outline: none;

    background: transparent;
    color: inherit;

    text-align: left;

    border-bottom: 1px solid rgba(255, 255, 255, 0.05);

    transition: background 0.1s;
    cursor: pointer;

    appearance: none;
  }

  .notif-item:last-child {
    border-bottom: none;
  }
  .notif-item:hover {
    background: rgba(12, 194, 173, 0.12);
  }
  .notif-item.unread {
    background: rgba(12, 194, 173, 0.14);
  }
  .notif-item.unread:hover {
    background: rgba(12, 194, 173, 0.18);
  }

  .notif-icon {
    font-size: 20px;
    flex-shrink: 0;
    margin-top: 1px;
  }

  .notif-body {
    flex: 1;
    min-width: 0;
  }

  .notif-msg {
    margin: 0 0 3px;
    font-size: 14px;
    color: var(--text);
    line-height: 1.4;
  }

  .notif-time {
    font-size: 12px;
    color: var(--muted);
  }

  /* ---- Content ---- */
  .content {
    width: 100%;
    max-width: 1240px;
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
      border-bottom: 1px solid var(--glass-border);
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
  .user-card {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px 12px;
    border: 1px solid rgba(255, 255, 255, 0.06);
    border-radius: 14px;
    background: rgba(255, 255, 255, 0.02);
    color: var(--text);
    text-align: left;
    transition:
      background 0.2s,
      border-color 0.2s,
      transform 0.2s;
  }

  .user-card:hover {
    background: rgba(12, 194, 173, 0.08);
    border-color: rgba(12, 194, 173, 0.24);
    transform: translateY(-1px);
  }

  .user-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(12, 194, 173, 0.14);
    color: var(--primary);
    font-weight: 700;
    border: 1px solid rgba(12, 194, 173, 0.22);
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-meta {
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .user-meta strong {
    font-size: 14px;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-meta span {
    font-size: 12px;
    color: var(--muted);
  }

  .user-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(12, 194, 173, 0.14);
    color: var(--primary);
    font-weight: 700;
    border: 1px solid rgba(12, 194, 173, 0.22);
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .notif-actions {
  display: flex;
  gap: 8px;
  margin-top: 6px;
}

/* Shared style */
.notif-accept,
.notif-decline {
  border: none;
  padding: 6px 12px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
}

/* Accept button (primary) */
.notif-accept {
  background: #0cc2ad;
  color: #00221f;
}

.notif-accept:hover {
  background: #10d6bf;
  transform: translateY(-1px);
}

/* Decline button (subtle) */
.notif-decline {
  background: rgba(255, 255, 255, 0.08);
  color: #ccc;
}

.notif-decline:hover {
  background: rgba(255, 255, 255, 0.15);
  color: #fff;
}
</style>
