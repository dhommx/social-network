<script>
  import { onMount, onDestroy } from "svelte";
  import { api, fileUrl } from "./api";
  import { initWS, destroyWS, onWS } from "./ws.js";
  import Dialog from "./components/Dialog.svelte";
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
  import { groupsCreateOpen } from "./stores/groupsUiStore.js";

  let page = "register";
  let user = null;
  let activeGroupId = null;
  let viewingUserId = null;
  let sessionCheckInterval = null;

  // Notifications
  let notifications = [];
  let showNotifs = false;
  let theme = "dark";
  let hasRestored = false;
  let navTrail = [];
  let lastNavSnapshot = null;
  let applyingHistoryBack = false;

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

  function logout() {
    user = null;
    page = "login";
    notifications = [];
    showNotifs = false;
    activeGroupId = null;
    viewingUserId = null;
    navTrail = [];
    lastNavSnapshot = null;
    applyingHistoryBack = false;
    destroyWS();
    localStorage.removeItem(NAV_KEY);
  }

  function getNavSnapshot() {
    return {
      page,
      activeGroupId: activeGroupId ?? null,
      viewingUserId: viewingUserId ?? null,
    };
  }

  function sameNavSnapshot(a, b) {
    return (
      a.page === b.page &&
      (a.activeGroupId ?? null) === (b.activeGroupId ?? null) &&
      (a.viewingUserId ?? null) === (b.viewingUserId ?? null)
    );
  }

  function goBackOnePage() {
    showNotifs = false;
    if (navTrail.length === 0) {
      if (page === "group-detail") {
        page = "groups";
        activeGroupId = null;
      } else if (page === "other-profile") {
        page = "users";
        viewingUserId = null;
      } else {
        page = "feed";
        activeGroupId = null;
        viewingUserId = null;
      }
      return;
    }
    const previous = navTrail[navTrail.length - 1];
    navTrail = navTrail.slice(0, -1);
    applyingHistoryBack = true;
    page = previous.page;
    activeGroupId = previous.activeGroupId ?? null;
    viewingUserId = previous.viewingUserId ?? null;
  }

  async function validateSession() {
    if (!user) return; // Not logged in, skip validation

    try {
      // Try to verify session by calling /me endpoint
      const response = await fetch("http://localhost:8080/api/me", {
        credentials: "include",
      });
      
      if (!response.ok) {
        // Session is invalid or expired
        console.warn("Session validation failed. Logging out...");
        logout();
      }
    } catch (err) {
      // Network error or other issue - don't log out on network errors
      console.error("Session validation error:", err);
    }
  }

  function startSessionCheck() {
    // Check session every 30 seconds (30000ms)
    sessionCheckInterval = setInterval(() => {
      validateSession();
    }, 30000);
  }

  function stopSessionCheck() {
    if (sessionCheckInterval) {
      clearInterval(sessionCheckInterval);
      sessionCheckInterval = null;
    }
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

    // Listen for session expiration events from API
    window.addEventListener("session-expired", () => {
      console.warn("Session expired detected");
      logout();
    });

    try {
      user = await api("/me");
      const restored = restoreNav();
      if (!restored) page = "feed";
      hasRestored = true;
      loadNotifications();
      startWS();
      startSessionCheck(); // Start periodic session validation
    } catch (err) {
      page = "login";
    }
  });

  onDestroy(() => {
    stopSessionCheck(); // Stop session check when app is destroyed
    destroyWS();
    window.removeEventListener("session-expired", logout);
  });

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

  function toggleGroupsCreate() {
    $groupsCreateOpen = !$groupsCreateOpen;
  }

  function handleViewProfile(userId) {
    if (user && userId == user.id) {
      page = "profile";
      return;
    }
    viewingUserId = userId;
    page = "other-profile";
  }

  function handleBackFromProfile() {
    goBackOnePage();
  }

  async function handleLogout() {
    stopSessionCheck();
    destroyWS();
    try {
      await api("/logout");
    } catch {}
    logout();
  }

  $: if (hasRestored && page !== "login" && page !== "register") {
    persistNav();
  }

  $: {
    const current = getNavSnapshot();
    if (!hasRestored || page === "login" || page === "register") {
      lastNavSnapshot = current;
      applyingHistoryBack = false;
    } else if (!lastNavSnapshot) {
      lastNavSnapshot = current;
    } else if (!sameNavSnapshot(current, lastNavSnapshot)) {
      if (!applyingHistoryBack && lastNavSnapshot.page !== "login" && lastNavSnapshot.page !== "register") {
        navTrail = [...navTrail, lastNavSnapshot];
        if (navTrail.length > 60) navTrail = navTrail.slice(-60);
      }
      lastNavSnapshot = current;
      applyingHistoryBack = false;
    }
  }

  $: if (page !== "groups" && $groupsCreateOpen) {
    $groupsCreateOpen = false;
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
              {#if page === "feed"}
                <button
                  class="feed-top-btn"
                  on:click={() => handlePageChange("new-post")}
                >
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
                  New Post
                </button>
              {/if}
              {#if page === "groups"}
                <button
                  class="groups-top-btn"
                  class:cancel={$groupsCreateOpen}
                  on:click={toggleGroupsCreate}
                >
                  {#if $groupsCreateOpen}
                    <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
                    Cancel
                  {:else}
                    <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
                    New Group
                  {/if}
                </button>
              {/if}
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

        <main class="content" class:fullwidth={page === "chat"} class:groups-layout={page === "groups" || page === "group-detail"}>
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
              on:newPost={() => handlePageChange("new-post")}
            />
          {:else if page === "new-post"}
            <NewPost on:created={() => (page = "feed")} />
          {:else if page === "users"}
            <Users
              on:back={goBackOnePage}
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
              on:back={goBackOnePage}
              on:openGroup={(e) => {
                activeGroupId = e.detail;
                page = "group-detail";
              }}
            />
          {:else if page === "group-detail"}
            <GroupDetail
              groupId={activeGroupId}
              on:back={goBackOnePage}
            />
          {:else if page === "chat"}
            <Chat />
          {:else if page === "settings"}
            <EditProfile
              on:toProfile={() => (page = "profile")}
              on:profileUpdated={() => (page = "profile")}
              on:accountDeleted={logout}
            />
          {:else}
            <p>Unknown page</p>
          {/if}
        </main>
      </section>
    </div>
  {/if}
</div>

<Dialog />

<svelte:window on:click={closeNotifs} />

<style>
  :global(body) {
    margin: 0;
    font-family: "Inter", "Segoe UI", sans-serif;
    background: var(--body-bg);
    background-attachment: fixed;
    min-height: 100vh;
    color: var(--text);
  }

  .app {
    min-height: 100vh;
  }

  /* ---- Shell ---- */
  .shell {
    min-height: 100vh;
    display: grid;
    grid-template-columns: 244px 1fr;
  }

  /* ---- Sidebar ---- */
  .leftnav {
    position: sticky;
    top: 0;
    height: 100vh;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 18px 14px;
    border-right: 1px solid var(--sidebar-border);
    background: var(--sidebar-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    box-shadow: 1px 0 0 var(--border-subtle), 8px 0 32px rgba(0, 0, 0, 0.18);
  }

  .leftnav-top {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .brand {
    border: none;
    background: transparent;
    padding: 6px 10px;
    text-align: left;
    font-family: "Inter", "Segoe UI", sans-serif;
    font-size: 1.3rem;
    font-weight: 800;
    color: var(--primary);
    letter-spacing: 0.05em;
    text-transform: uppercase;
    text-shadow: var(--shadow-neon);
    transition: opacity 0.2s;
  }

  .brand:hover {
    opacity: 0.85;
  }

  /* ---- Nav links ---- */
  .side-links {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .side-link {
    display: flex;
    align-items: center;
    gap: 11px;
    width: 100%;
    padding: 10px 13px;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 14px;
    font-size: 14px;
    font-weight: 500;
    color: var(--muted);
    justify-content: flex-start;
    transition:
      background 0.2s ease,
      color 0.2s ease,
      border-color 0.2s ease,
      box-shadow 0.2s ease;
  }

  .side-link:hover {
    background: var(--nav-hover-bg);
    border-color: var(--border-subtle);
    color: var(--text);
  }

  .side-link.active {
    color: var(--primary);
    font-weight: 700;
    background: var(--nav-active-bg);
    border-color: var(--nav-active-border);
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.06);
  }

  /* ---- User card ---- */
  .user-card {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 14px;
    background: var(--surface);
    color: var(--text);
    text-align: left;
    transition: background 0.2s, border-color 0.2s, transform 0.2s;
  }

  .user-card:hover {
    background: var(--nav-active-bg);
    border-color: var(--primary-border);
    transform: translateY(-1px);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--primary-subtle);
    color: var(--primary);
    font-weight: 700;
    font-size: 15px;
    border: 1.5px solid var(--primary-border);
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .user-meta {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .user-meta strong {
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-meta span {
    font-size: 11px;
    color: var(--muted);
  }

  /* ---- Signout ---- */
  .leftnav-bottom {
    display: flex;
    padding: 6px 2px;
  }

  .signout-btn {
    padding: 9px 16px;
    border: 1.5px solid var(--danger-subtle);
    background: transparent;
    color: var(--danger);
    border-radius: 12px;
    font-size: 13px;
    font-weight: 700;
    width: 100%;
    transition: background 0.2s, border-color 0.2s, box-shadow 0.2s;
  }

  .signout-btn:hover {
    background: var(--danger-subtle);
    border-color: rgba(244, 63, 94, 0.38);
    box-shadow: 0 0 12px rgba(244, 63, 94, 0.15);
  }

  /* ---- Content area ---- */
  .content-area {
    min-width: 0;
    padding: 28px 32px 36px;
  }

  .content-top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 18px;
  }

  .content-title-wrap h1 {
    margin: 0;
    font-size: 1.9rem;
    font-weight: 800;
    color: var(--text);
    line-height: 1.1;
    letter-spacing: -0.01em;
  }

  .content-title-wrap p {
    margin: 5px 0 0;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.11em;
    font-size: 10px;
    font-weight: 600;
  }

  .content-actions {
    position: relative;
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .feed-top-btn {
    height: 40px;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 0 14px;
    border-radius: 12px;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    cursor: pointer;
    transition: background 0.2s, border-color 0.2s, color 0.2s, box-shadow 0.2s;
  }

  .feed-top-btn:hover {
    background: var(--nav-active-bg);
    box-shadow: var(--shadow-neon);
  }

  .groups-top-btn {
    height: 40px;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 0 14px;
    border-radius: 12px;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    cursor: pointer;
    transition: background 0.2s, border-color 0.2s, color 0.2s, box-shadow 0.2s;
  }

  .groups-top-btn:hover {
    background: var(--nav-active-bg);
    box-shadow: var(--shadow-neon);
  }

  .groups-top-btn.cancel {
    border-color: var(--border);
    background: var(--surface);
    color: var(--muted);
  }

  .groups-top-btn.cancel:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
    box-shadow: none;
  }

  /* ---- Action buttons (theme + notif) ---- */
  .theme-top-btn,
  .notif-btn {
    height: 40px;
    width: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
    font-size: 16px;
    cursor: pointer;
    position: relative;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
    transition: background 0.2s, border-color 0.2s, color 0.2s, box-shadow 0.2s;
  }

  .theme-top-btn:hover,
  .notif-btn:hover {
    background: var(--nav-active-bg);
    border-color: var(--primary-border);
    color: var(--primary);
    box-shadow: var(--shadow-neon);
  }

  /* ---- Notification badge ---- */
  .badge {
    position: absolute;
    top: 3px;
    right: 3px;
    background: var(--danger);
    color: #fff;
    font-size: 9px;
    font-weight: 800;
    min-width: 15px;
    height: 15px;
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 3px;
    line-height: 1;
    border: 1.5px solid var(--bg);
  }

  /* ---- Notification dropdown ---- */
  .notif-wrapper {
    position: relative;
  }

  .notif-dropdown {
    position: absolute;
    top: calc(100% + 10px);
    right: 0;
    width: 340px;
    background: var(--glass-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-xl);
    z-index: 200;
    overflow: hidden;
    animation: rise-in 200ms ease-out;
  }

  .notif-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 16px 12px;
    font-weight: 700;
    font-size: 15px;
    color: var(--text);
    border-bottom: 1px solid var(--border-subtle);
  }

  .all-read {
    font-size: 11px;
    color: var(--primary);
    font-weight: 600;
    letter-spacing: 0.03em;
  }

  .notif-list {
    max-height: 380px;
    overflow-y: auto;
  }

  .notif-empty {
    padding: 30px 16px;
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
    border-bottom: 1px solid var(--border-subtle);
    transition: background 0.14s;
    cursor: pointer;
    appearance: none;
  }

  .notif-item:last-child {
    border-bottom: none;
  }

  .notif-item:hover {
    background: var(--nav-hover-bg);
  }

  .notif-item.unread {
    background: var(--primary-subtle);
  }

  .notif-item.unread:hover {
    background: var(--nav-active-bg);
  }

  .notif-icon {
    font-size: 18px;
    flex-shrink: 0;
    margin-top: 2px;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--surface-2);
    border-radius: 10px;
    border: 1px solid var(--border-subtle);
  }

  .notif-body {
    flex: 1;
    min-width: 0;
  }

  .notif-msg {
    margin: 0 0 4px;
    font-size: 13px;
    color: var(--text);
    line-height: 1.45;
  }

  .notif-time {
    font-size: 11px;
    color: var(--muted-2);
  }

  .notif-actions {
    display: flex;
    gap: 6px;
    margin-top: 7px;
  }

  .notif-accept,
  .notif-decline {
    border: none;
    padding: 5px 12px;
    border-radius: 8px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .notif-accept {
    background: var(--primary);
    color: var(--primary-btn-text);
  }

  .notif-accept:hover {
    filter: brightness(1.1);
    transform: translateY(-1px);
  }

  .notif-decline {
    background: var(--surface-2);
    color: var(--muted);
    border: 1px solid var(--border);
  }

  .notif-decline:hover {
    background: var(--surface);
    color: var(--text);
  }

  /* ---- Page content ---- */
  .content {
    width: 100%;
    max-width: 1240px;
    padding: 8px 0 24px;
    animation: rise-in 380ms ease-out;
  }

  .content.fullwidth {
    max-width: 100%;
    padding-top: 0;
  }

  .content.groups-layout {
    max-width: 100%;
  }

  .content.auth {
    padding: 0;
    max-width: 100%;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  /* ---- Responsive: medium ---- */
  @media (max-width: 980px) {
    .shell {
      grid-template-columns: 78px 1fr;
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
      font-size: 0.95rem;
    }

    .side-link {
      justify-content: center;
      padding: 11px 8px;
    }

    .side-link span {
      display: none;
    }

    .user-meta,
    .user-card > :not(.user-avatar) {
      display: none;
    }

    .user-card {
      justify-content: center;
      padding: 8px;
    }

    .content-area {
      padding: 18px 16px 26px;
    }

    .content-title-wrap h1 {
      font-size: 1.5rem;
    }

    .notif-dropdown {
      right: 0;
      width: min(92vw, 340px);
    }
  }

  /* ---- Responsive: mobile ---- */
  @media (max-width: 680px) {
    .shell {
      grid-template-columns: 1fr;
    }

    .leftnav {
      position: static;
      height: auto;
      border-right: none;
      border-bottom: 1px solid var(--sidebar-border);
      padding: 10px 12px;
    }

    .leftnav-top {
      gap: 8px;
    }

    .brand {
      font-size: 1rem;
      text-align: left;
    }

    .brand::before {
      content: "";
      font-size: 0;
    }

    .side-links {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }

    .side-link {
      justify-content: center;
      padding: 9px 6px;
    }

    .leftnav-bottom {
      padding: 0;
      margin-top: 6px;
    }

    .content-area {
      padding: 16px 14px 24px;
    }

    .content-top {
      align-items: center;
      margin-bottom: 14px;
    }

    .content-title-wrap p {
      display: none;
    }
  }
</style>
