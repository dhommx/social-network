<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import EditProfile from "./EditProfile.svelte";

  const dispatch = createEventDispatcher();

  let user = null;
  let myPosts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let showEditor = false;
  let focusedImage = null;
  let focusedImageScale = 1;
  let copyButtonLabel = "Copy";
  let detailsPopupText = "";
  let copyLabelResetTimer;
  let detailsPopupTimer;
  let isDraggingImage = false;
  let dragStartX = 0;
  let dragStartY = 0;
  let panStartX = 0;
  let panStartY = 0;
  let panX = 0;
  let panY = 0;
  let imageStageEl;

  async function load() {
    try {
      user = await api("/me");
      console.log(user)
      await loadMyPosts();
    } catch {
      user = null;
    }
  }

  async function loadMyPosts() {
    try {
      myPosts = await api("/myposts");
    } catch (e) {
      console.error("Failed to load my posts:", e);
      myPosts = [];
    }
  }

  async function loadComments(postId) {
    try {
      comments[postId] = await api(`/comments?post_id=${postId}`);
    } catch (e) {
      console.error("Failed to load comments:", e);
    }
  }

  let stats = { followers: 0, following: 0 };
  let followRequests = [];
  let userListModal = null; // null | { title, users[] }

  async function openFollowersList() {
    const list = await api("/followers-list?id=" + user.id);
    userListModal = { title: "Followers", users: list };
  }

  async function openFollowingList() {
    const list = await api("/following-list?id=" + user.id);
    userListModal = { title: "Following", users: list };
  }

  async function loadFollowRequests() {
    if (!user || !user.isPrivate) {
      followRequests = [];
      return;
    }

    try {
      followRequests = await api("/follow-requests");
    } catch (e) {
      console.error("Failed to load follow requests:", e);
      followRequests = [];
    }
  }

  async function respondFollowRequest(followerId, action) {
    try {
      await api("/follow-request/respond", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ followerId, action })
      });
      await loadFollowRequests();
      stats = await api("/follow-stats?id=" + user.id);
    } catch (e) {
      console.error("Failed to respond to follow request:", e);
    }
  }

  $: if (user) {
    (async () => {
      try {
        stats = await api("/follow-stats?id=" + user.id);
      } catch (e) {
        console.error("Failed to load follow stats:", e);
      }
    })();
    loadFollowRequests();
  }

  async function logout() {
    await api("/logout");
    user = null;
    dispatch('logout');
  }

  function toFeed() {
    dispatch('toFeed');
  }

  async function updatePrivacy(isPrivate) {
    try {
      await api("/update-privacy", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ isPrivate })
      });
      user.isPrivate = isPrivate;
    } catch (e) {
      console.error("Failed to update privacy:", e);
    }
  }

  function editProfile() {
    showEditor = true;
  }

  async function closeEditorAndRefresh() {
    showEditor = false;
    await load();
  }

  function toggleComments(postId) {
    showComments[postId] = !showComments[postId];
    if (showComments[postId]) {
      loadComments(postId);
    }
  }

  async function addComment(postId) {
    if (!newComment[postId]?.trim()) return;
    try {
      await api("/comments", {
        method: "POST",
        body: JSON.stringify({ post_id: postId, content: newComment[postId] })
      });
      newComment[postId] = "";
      loadComments(postId);
    } catch (e) {
      alert(e.message);
    }
  }

  function extractFileName(src) {
    const cleanPath = src.split("?")[0] || "";
    const rawName = cleanPath.substring(cleanPath.lastIndexOf("/") + 1) || "image";
    return decodeURIComponent(rawName);
  }

  function formatBytes(bytes) {
    if (!bytes) return "Unknown";
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }

  async function loadFocusedImageMeta(src) {
    let width = 0;
    let height = 0;
    let bytes = 0;

    try {
      const image = new Image();
      await new Promise((resolve, reject) => {
        image.onload = resolve;
        image.onerror = reject;
        image.src = src;
      });
      width = image.naturalWidth;
      height = image.naturalHeight;
    } catch (e) {
      console.error("Could not read image dimensions:", e);
    }

    try {
      const response = await fetch(src);
      if (response.ok) {
        const blob = await response.blob();
        bytes = blob.size;
      }
    } catch (e) {
      console.error("Could not read image file size:", e);
    }

    if (!focusedImage || focusedImage.src !== src) return;
    focusedImage = { ...focusedImage, width, height, bytes };
    requestAnimationFrame(() => {
      applyZoom(focusedImageScale);
    });
  }

  function getPanBounds(scale) {
    if (!imageStageEl || !focusedImage?.width || !focusedImage?.height) {
      return { maxX: 0, maxY: 0 };
    }

    const stageW = imageStageEl.clientWidth;
    const stageH = imageStageEl.clientHeight;
    if (!stageW || !stageH) return { maxX: 0, maxY: 0 };

    const fitScale = Math.min(stageW / focusedImage.width, stageH / focusedImage.height, 1);
    const baseW = focusedImage.width * fitScale;
    const baseH = focusedImage.height * fitScale;
    const scaledW = baseW * scale;
    const scaledH = baseH * scale;

    return {
      maxX: Math.max(0, (scaledW - stageW) / 2),
      maxY: Math.max(0, (scaledH - stageH) / 2)
    };
  }

  function clampPan(x, y, scale = focusedImageScale) {
    const { maxX, maxY } = getPanBounds(scale);
    return {
      x: Math.min(maxX, Math.max(-maxX, x)),
      y: Math.min(maxY, Math.max(-maxY, y))
    };
  }

  function applyZoom(nextScale) {
    const safeScale = Math.max(1, Math.min(3, +nextScale.toFixed(2)));
    focusedImageScale = safeScale;

    if (safeScale <= 1) {
      panX = 0;
      panY = 0;
      isDraggingImage = false;
      return;
    }

    const clamped = clampPan(panX, panY, safeScale);
    panX = clamped.x;
    panY = clamped.y;
  }

  function setBodyScrollLock(locked) {
    if (typeof document === "undefined") return;
    document.body.style.overflow = locked ? "hidden" : "";
  }

  function showDetailsPopup() {
    if (!focusedImage) return;
    const details = `${focusedImage.fileName} • ${focusedImage.width || "Unknown"} x ${focusedImage.height || "Unknown"} • ${formatBytes(focusedImage.bytes)}`;
    detailsPopupText = details;
    clearTimeout(detailsPopupTimer);
    detailsPopupTimer = setTimeout(() => {
      detailsPopupText = "";
    }, 2200);
  }

  function openFocusedImage(src) {
    focusedImage = {
      src,
      fileName: extractFileName(src),
      width: 0,
      height: 0,
      bytes: 0
    };
    focusedImageScale = 1;
    copyButtonLabel = "Copy";
    detailsPopupText = "";
    panX = 0;
    panY = 0;
    isDraggingImage = false;
    setBodyScrollLock(true);
    loadFocusedImageMeta(src);
  }

  function closeFocusedImage() {
    focusedImage = null;
    focusedImageScale = 1;
    copyButtonLabel = "Copy";
    detailsPopupText = "";
    panX = 0;
    panY = 0;
    isDraggingImage = false;
    clearTimeout(copyLabelResetTimer);
    clearTimeout(detailsPopupTimer);
    setBodyScrollLock(false);
  }

  function zoomIn() {
    applyZoom(focusedImageScale + 0.25);
  }

  function zoomOut() {
    applyZoom(focusedImageScale - 0.25);
  }

  async function copyFocusedImage() {
    if (!focusedImage) return;

    try {
      const response = await fetch(focusedImage.src);
      if (!response.ok) throw new Error("Image fetch failed");
      const blob = await response.blob();
      await navigator.clipboard.write([new ClipboardItem({ [blob.type]: blob })]);
      copyButtonLabel = "Copied";
      clearTimeout(copyLabelResetTimer);
      copyLabelResetTimer = setTimeout(() => {
        copyButtonLabel = "Copy";
      }, 1400);
    } catch (e) {
      console.error("Copy image failed:", e);
    }
  }

  function onPanStart(event) {
    if (!focusedImage || event.button !== 0 || focusedImageScale <= 1) return;
    isDraggingImage = true;
    dragStartX = event.clientX;
    dragStartY = event.clientY;
    panStartX = panX;
    panStartY = panY;
    event.preventDefault();
  }

  function onPanMove(event) {
    if (!isDraggingImage) return;
    const nextX = panStartX + (event.clientX - dragStartX);
    const nextY = panStartY + (event.clientY - dragStartY);
    const clamped = clampPan(nextX, nextY);
    panX = clamped.x;
    panY = clamped.y;
    event.preventDefault();
  }

  function onPanEnd() {
    isDraggingImage = false;
  }

  function onStageWheel(event) {
    event.preventDefault();
    if (!focusedImage) return;
    const zoomDelta = event.deltaY < 0 ? 0.12 : -0.12;
    applyZoom(focusedImageScale + zoomDelta);
  }

  function onWindowResize() {
    applyZoom(focusedImageScale);
  }

  onDestroy(() => {
    clearTimeout(copyLabelResetTimer);
    clearTimeout(detailsPopupTimer);
    onPanEnd();
    setBodyScrollLock(false);
  });

  onMount(() => {
    load();
    window.addEventListener("mousemove", onPanMove);
    window.addEventListener("mouseup", onPanEnd);
    window.addEventListener("resize", onWindowResize);
    return () => {
      window.removeEventListener("mousemove", onPanMove);
      window.removeEventListener("mouseup", onPanEnd);
      window.removeEventListener("resize", onWindowResize);
    };
  });
</script>

{#if user}
  {#if showEditor}
    <EditProfile on:toProfile={closeEditorAndRefresh} on:profileUpdated={closeEditorAndRefresh} />
  {:else}
    <!-- Profile Header (Instagram-style) -->
    <div class="profile-header">
      <div class="avatar-wrap">
        {#if user.avatar}
          <img src={"http://localhost:8080/" + user.avatar} alt="Avatar" class="avatar" />
        {:else}
          <div class="avatar avatar-placeholder">
            {user.firstName.charAt(0).toUpperCase()}
          </div>
        {/if}
      </div>

      <div class="profile-info">
        <div class="profile-top-row">
          <h2 class="profile-name">{user.firstName} {user.lastName}</h2>
          <button on:click={editProfile} class="btn-edit">Edit Profile</button>
        </div>

        {#if user.nickname}
          <p class="profile-handle">@{user.nickname}</p>
        {/if}

        <div class="profile-stats">
          <div class="stat">
            <strong>{myPosts.length}</strong>
            <span>Posts</span>
          </div>
          <button class="stat stat-btn" on:click={openFollowersList}>
            <strong>{stats.followers}</strong>
            <span>Followers</span>
          </button>
          <button class="stat stat-btn" on:click={openFollowingList}>
            <strong>{stats.following}</strong>
            <span>Following</span>
          </button>
        </div>

        {#if user.about}
          <p class="profile-bio">{user.about}</p>
        {/if}

        <div class="profile-meta">
          {#if user.email}
            <span class="meta-item">
              <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M20 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zm0 4l-8 5-8-5V6l8 5 8-5v2z"/></svg>
              {user.email}
            </span>
          {/if}
          {#if user.dob}
            <span class="meta-item">
              <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M9 11H7v2h2v-2zm4 0h-2v2h2v-2zm4 0h-2v2h2v-2zm2-7h-1V2h-2v2H8V2H6v2H5c-1.11 0-1.99.9-1.99 2L3 20c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zm0 16H5V9h14v11z"/></svg>
              {user.dob}
            </span>
          {/if}
        </div>
      </div>
    </div>

    <!-- Privacy Toggle -->
    <div class="privacy-bar">
      <span class="privacy-label">Profile visibility:</span>
      <div class="privacy-toggle">
        <label class="toggle-option" class:active={!user.isPrivate}>
          <input type="radio" bind:group={user.isPrivate} value={false} on:change={() => updatePrivacy(false)} />
          🌍 Public
        </label>
        <label class="toggle-option" class:active={user.isPrivate}>
          <input type="radio" bind:group={user.isPrivate} value={true} on:change={() => updatePrivacy(true)} />
          🔒 Private
        </label>
      </div>
      <button on:click={logout} class="btn-logout">Sign out</button>
    </div>

    {#if user.isPrivate}
      <div class="follow-requests-panel">
        <h3>Pending Follow Requests</h3>
        {#if followRequests.length === 0}
          <p>No follow requests at this time.</p>
        {:else}
          <ul class="follow-requests-list">
            {#each followRequests as req}
              <li class="follow-request-item">
                <div class="request-user">
                  <span>{req.firstName} {req.lastName}{req.nickname ? ` (@${req.nickname})` : ''}</span>
                </div>
                <div class="request-actions">
                  <button class="btn-accept" on:click={() => respondFollowRequest(req.id, 'accept')}>Accept</button>
                  <button class="btn-reject" on:click={() => respondFollowRequest(req.id, 'reject')}>Reject</button>
                </div>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {/if}

    <!-- Posts -->
    <div class="posts-section">
      <h3 class="section-title">Posts</h3>
      {#if myPosts.length === 0}
        <div class="empty-posts">
          <p>You haven't posted anything yet.</p>
        </div>
      {:else}
        {#each myPosts as post}
          <div class="post">
            <div class="post-header">
              <span class="post-badge">
                {#if post.privacy === "almost_private"}🔒 Followers
                {:else if post.privacy === "private"}🔐 Selected
                {:else}🌍 Public{/if}
              </span>
              <small class="post-time">{post.createdAt}</small>
            </div>

            {#if post.content}
              <p class="post-text">{post.content}</p>
            {/if}

            {#if post.image}
              <div class="post-img-wrap">
                <button
                  type="button"
                  class="img-focus-btn"
                  on:click={() => openFocusedImage("http://localhost:8080/" + post.image)}
                  aria-label="Open image"
                >
                  <img src={"http://localhost:8080/" + post.image} alt="User post" />
                </button>
              </div>
            {/if}

            <div class="post-actions">
              <button on:click={() => toggleComments(post.id)} class="action-btn">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                  <path d="M21.99 4c0-1.1-.89-2-1.99-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h14l4 4-.01-18z"/>
                </svg>
                Comments
              </button>
            </div>

            {#if showComments[post.id]}
              <div class="comments">
                {#each comments[post.id] || [] as comment}
                  <div class="comment">
                    <span class="comment-author">{comment.author}</span>
                    <span class="comment-text">{comment.content}</span>
                    <span class="comment-time">{comment.createdAt}</span>
                  </div>
                {/each}
                <div class="comment-input-row">
                  <input bind:value={newComment[post.id]} placeholder="Add a comment..." class="comment-input" />
                  <button on:click={() => addComment(post.id)} class="comment-send">Reply</button>
                </div>
              </div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>
  {/if}
{:else}
  <p class="not-logged">Not logged in</p>
{/if}

{#if userListModal}
  <button class="user-list-backdrop" on:click={() => userListModal = null} aria-label="Close"></button>
  <div class="user-list-modal" role="dialog" aria-modal="true">
    <div class="user-list-header">
      <span>{userListModal.title}</span>
      <button class="user-list-close" on:click={() => userListModal = null}>✕</button>
    </div>
    <div class="user-list-body">
      {#if userListModal.users.length === 0}
        <p class="user-list-empty">No users yet.</p>
      {:else}
        {#each userListModal.users as u}
          <button class="user-list-item" on:click={() => { dispatch('openProfile', { userId: u.id }); userListModal = null; }}>
            <div class="uli-avatar">
              {#if u.avatar}
                <img src={"http://localhost:8080/" + u.avatar} alt="avatar" />
              {:else}
                {u.firstName.charAt(0).toUpperCase()}
              {/if}
            </div>
            <div class="uli-name">
              {u.firstName} {u.lastName}
              {#if u.nickname}<span class="uli-nick">@{u.nickname}</span>{/if}
            </div>
          </button>
        {/each}
      {/if}
    </div>
  </div>
{/if}

{#if focusedImage}
  <div class="image-lightbox">
    <button type="button" class="image-lightbox-backdrop" on:click={closeFocusedImage} aria-label="Close image"></button>
    <div class="image-lightbox-panel" role="dialog" aria-modal="true" aria-label="Focused image" tabindex="-1">
      <div class="image-lightbox-toolbar">
        <button type="button" class="tool-btn" on:click={zoomIn} aria-label="Zoom in" title="Zoom in">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M15 11h-2V9a1 1 0 0 0-2 0v2H9a1 1 0 0 0 0 2h2v2a1 1 0 0 0 2 0v-2h2a1 1 0 1 0 0-2z"/><path d="M11 2a9 9 0 0 1 7.03 14.62l3.17 3.18a1 1 0 0 1-1.41 1.41l-3.18-3.17A9 9 0 1 1 11 2zm0 2a7 7 0 1 0 0 14 7 7 0 0 0 0-14z"/></svg>
          <span>Zoom In</span>
        </button>
        <button type="button" class="tool-btn" on:click={zoomOut} disabled={focusedImageScale <= 1} aria-label="Zoom out" title="Zoom out">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M9 11h6a1 1 0 0 1 0 2H9a1 1 0 1 1 0-2z"/><path d="M11 2a9 9 0 0 1 7.03 14.62l3.17 3.18a1 1 0 0 1-1.41 1.41l-3.18-3.17A9 9 0 1 1 11 2zm0 2a7 7 0 1 0 0 14 7 7 0 0 0 0-14z"/></svg>
          <span>Zoom Out</span>
        </button>
        <button type="button" class="tool-btn" on:click={showDetailsPopup} aria-label="View details" title="View details">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M11 17h2v-6h-2v6zm0-8h2V7h-2v2zm1 13C6.48 22 2 17.52 2 12S6.48 2 12 2s10 4.48 10 10-4.48 10-10 10z"/></svg>
          <span>Details</span>
        </button>
        <a class="tool-btn" href={focusedImage.src} download={focusedImage.fileName} aria-label="Save image" title="Save image">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M5 20h14v-2H5v2zm7-18-5.5 5.5 1.41 1.41L11 6.83V16h2V6.83l3.09 3.08 1.41-1.41L12 2z"/></svg>
          <span>Save</span>
        </a>
        <button type="button" class="tool-btn" on:click={copyFocusedImage} aria-label="Copy image" title="Copy image">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M16 1H4c-1.1 0-2 .9-2 2v12h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z"/></svg>
          <span>{copyButtonLabel}</span>
        </button>
        <button type="button" class="image-lightbox-close" on:click={closeFocusedImage} aria-label="Close image" title="Close">
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M18.3 5.71 12 12l6.3 6.29-1.41 1.41L10.59 13.4 4.29 19.7 2.88 18.29 9.17 12 2.88 5.71 4.29 4.3l6.3 6.29 6.29-6.3z"/></svg>
        </button>
      </div>

      <button
        type="button"
        class="image-stage"
        class:panning={isDraggingImage}
        class:zoomable={focusedImageScale > 1}
        bind:this={imageStageEl}
        aria-label="Draggable image stage"
        on:mousedown={onPanStart}
        on:wheel={onStageWheel}
      >
        <img src={focusedImage.src} alt="Focused post" draggable="false" style={`transform: translate(${panX}px, ${panY}px) scale(${focusedImageScale});`} />
      </button>

      {#if detailsPopupText}
        <p class="image-mini-popup">{detailsPopupText}</p>
      {/if}
    </div>
  </div>
{/if}

<style>
  .profile-header,
  .privacy-bar,
  .post,
  .follow-requests-panel,
  .empty-posts {
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    box-shadow: var(--card-shadow);
  }

  .profile-header {
    display: flex;
    gap: 24px;
    align-items: flex-start;
    border-radius: var(--radius-lg);
    padding: 24px;
    margin-bottom: 12px;
  }

  .avatar {
    width: 90px;
    height: 90px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid rgba(59, 130, 246, 0.35);
    display: block;
  }

  .avatar-placeholder {
    width: 90px;
    height: 90px;
    border-radius: 50%;
    border: 2px solid rgba(59, 130, 246, 0.35);
    background: rgba(59, 130, 246, 0.12);
    color: #E6EDF3;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 2rem;
    font-weight: 700;
  }

  .profile-info {
    flex: 1;
    min-width: 0;
  }

  .profile-top-row {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 4px;
    flex-wrap: wrap;
  }

  .profile-name {
    font-size: 1.5rem;
    color: #E6EDF3;
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .btn-edit {
    padding: 7px 14px;
    border: 1px solid rgba(59, 130, 246, 0.36);
    background: rgba(59, 130, 246, 0.08);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    width: auto;
  }

  .btn-edit:hover {
    background: rgba(59, 130, 246, 0.16);
  }

  .profile-handle,
  .post-time,
  .comment-time {
    color: var(--muted);
  }

  .profile-stats {
    display: flex;
    gap: 24px;
    margin-bottom: 10px;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1px;
  }

  .stat strong {
    font-size: 1.1rem;
    color: #e4f4ff;
  }

  .stat span {
    font-size: 11px;
    color: #88a3bc;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .profile-bio,
  .comment-text {
    color: #d0e5f7;
  }

  .profile-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
  }

  .meta-item {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    color: #96b1ca;
  }

  .privacy-bar {
    display: flex;
    align-items: center;
    gap: 12px;
    border-radius: var(--radius-md);
    padding: 14px 16px;
    margin-bottom: 14px;
    flex-wrap: wrap;
  }

  .privacy-label {
    font-size: 11px;
    font-weight: 700;
    color: #8ea9c3;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .privacy-toggle {
    display: flex;
    gap: 6px;
    flex: 1;
  }

  .toggle-option {
    padding: 6px 14px;
    border-radius: 999px;
    border: 1px solid #234057;
    background: #0c1522;
    color: #9AA4AF;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .toggle-option.active {
    background: rgba(59, 130, 246, 0.14);
    border-color: var(--primary);
    color: var(--primary);
  }

  .toggle-option input[type="radio"] {
    display: none;
  }

  .btn-logout {
    padding: 6px 14px;
    border: 1px solid rgba(255, 95, 103, 0.55);
    background: rgba(255, 95, 103, 0.08);
    color: #ffafb4;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    width: auto;
    margin-left: auto;
    white-space: nowrap;
  }

  .btn-logout:hover {
    background: rgba(255, 95, 103, 0.15);
  }

  .section-title {
    font-size: 1rem;
    color: #d9edff;
    margin: 0 0 12px;
    padding-left: 4px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .post {
    border-radius: var(--radius-md);
    padding: 18px;
    margin-bottom: 14px;
  }

  .post-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
  }

  .post-badge {
    font-size: 11px;
    padding: 3px 10px 3px 8px;
    background: rgba(47, 107, 255, 0.1);
    border: 1px solid rgba(120, 160, 255, 0.2);
    border-radius: 999px;
    color: #9AA4AF;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .post-badge::before {
    content: "";
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #5EA2FF;
    box-shadow: 0 0 8px rgba(47, 107, 255, 0.4);
  }

  .post-text {
    margin: 0 0 10px;
    font-size: 14px;
    line-height: 1.6;
    color: #d0e5f7;
  }

  .post-img-wrap {
    margin-bottom: 10px;
    border-radius: 12px;
    overflow: hidden;
    border: 1px solid rgba(255,255,255,0.06);
    background: #08111c;
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .img-focus-btn {
    border: none;
    padding: 0;
    margin: 0;
    width: 100%;
    height: 100%;
    background: transparent;
    display: block;
  }

  .post-img-wrap img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    cursor: pointer;
  }

  .image-lightbox {
    position: fixed;
    inset: 0;
    z-index: 1200;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 24px;
    overflow: auto;
  }

  .image-lightbox-backdrop {
    position: fixed;
    inset: 0;
    border: none;
    background: rgba(2, 8, 15, 0.65);
    backdrop-filter: blur(10px);
    padding: 0;
    margin: 0;
  }

  .image-lightbox-panel {
    position: relative;
    z-index: 1;
    width: min(96vw, 1120px);
    margin: 0 auto;
    background: transparent;
    border: none;
    box-shadow: none;
    padding: 0;
  }

  .image-lightbox img {
    max-width: 100%;
    max-height: 100%;
    border-radius: 14px;
    border: none;
    object-fit: contain;
    transition: transform 0s;
    transform-origin: center center;
    pointer-events: none;
    display: block;
  }

  .image-stage {
    overflow: hidden;
    border-radius: 10px;
    border: none;
    background: transparent;
    width: 100%;
    height: min(78vh, calc(100vh - 190px));
    padding: 8px;
    display: flex;
    justify-content: center;
    align-items: center;
    cursor: default;
    user-select: none;
    -webkit-user-select: none;
    touch-action: none;
    box-sizing: border-box;
  }

  .image-stage.zoomable {
    cursor: grab;
  }

  .image-stage.panning {
    cursor: grabbing;
  }

  .image-lightbox-toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    margin-bottom: 10px;
  }

  .tool-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 10px;
    border: 1px solid #2a465b;
    background: rgba(11, 24, 38, 0.95);
    border-radius: 999px;
    color: #E6EDF3;
    font-size: 12px;
    text-decoration: none;
  }

  .tool-btn:hover {
    border-color: var(--primary);
    color: var(--primary);
  }

  .tool-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .image-lightbox-close {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    border: 1px solid #2b4c63;
    background: rgba(8, 17, 28, 0.92);
    color: #d9edff;
    font-size: 22px;
    line-height: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    margin-left: auto;
  }

  .image-lightbox-close:hover {
    border-color: var(--primary);
    color: var(--primary);
  }

  .image-mini-popup {
    margin: 10px auto 0;
    width: fit-content;
    max-width: min(92vw, 860px);
    padding: 7px 12px;
    border-radius: 999px;
    border: 1px solid #2a465b;
    background: rgba(8, 17, 28, 0.9);
    color: #d5ebff;
    font-size: 12px;
    text-align: center;
  }

  .action-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 10px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: #9AA4AF;
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    width: auto;
  }

  .action-btn:hover {
    border-color: rgba(59, 130, 246, 0.32);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
  }

  .comments {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid #1d3248;
  }

  .comment {
    display: flex;
    gap: 6px;
    align-items: baseline;
    padding: 5px 0;
    font-size: 13px;
    flex-wrap: wrap;
  }

  .comment-author {
    font-weight: 700;
    color: #e1f2ff;
  }

  .comment-input-row {
    display: flex;
    gap: 8px;
    margin-top: 10px;
  }

  .comment-input {
    flex: 1;
    padding: 9px 12px;
    border: 1.5px solid rgba(255,255,255,0.06);
    border-radius: 999px;
    font-size: 13px;
    background: #0F141B;
    color: #e4f0ff;
    margin: 0;
  }

  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-send {
    padding: 8px 14px;
    background: rgba(59, 130, 246, 0.16);
    color: #E6EDF3;
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
  }

  .comment-send:hover {
    background: rgba(59, 130, 246, 0.24);
  }

  .empty-posts {
    text-align: center;
    padding: 40px 20px;
    border-radius: var(--radius-md);
    color: var(--muted);
  }

  .empty-posts p {
    margin: 0;
  }

  .follow-requests-panel {
    border-radius: 12px;
    margin-bottom: 12px;
    padding: 12px;
  }

  .follow-requests-panel h3 {
    margin: 0 0 8px;
    font-size: 0.95rem;
    color: #d9edff;
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .follow-requests-list {
    list-style: none;
    padding: 0;
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .follow-request-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border: 1px solid rgba(255,255,255,0.06);
    border-radius: 10px;
    padding: 8px 10px;
    color: #c5dcf0;
    font-size: 13px;
  }

  .request-actions button {
    margin-left: 6px;
  }

  .btn-accept,
  .btn-reject {
    padding: 5px 10px;
    border-radius: 999px;
    border: none;
    cursor: pointer;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .btn-accept {
    background: rgba(59, 130, 246, 0.18);
    color: #E6EDF3;
  }

  .btn-reject {
    background: rgba(255, 95, 103, 0.18);
    color: #ffc3c7;
  }

  .not-logged {
    text-align: center;
    color: var(--muted);
  }

  @media (max-width: 600px) {
    .profile-header {
      flex-direction: column;
      align-items: center;
      text-align: center;
    }

    .profile-top-row,
    .profile-stats,
    .profile-meta {
      justify-content: center;
    }
  }

  .stat-btn {
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    color: inherit;
    font: inherit;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    transition: opacity 0.15s;
  }
  .stat-btn:hover { opacity: 0.75; }

  .user-list-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0,0,0,0.55);
    z-index: 200;
    border: none;
    cursor: default;
  }

  .user-list-modal {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    z-index: 201;
    width: 340px;
    max-width: 95vw;
    background: var(--card-bg);
    border: 1px solid rgba(120,160,255,0.15);
    border-radius: 14px;
    box-shadow: 0 8px 40px rgba(0,0,0,0.5);
    overflow: hidden;
  }

  .user-list-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 18px;
    font-weight: 700;
    font-size: 15px;
    border-bottom: 1px solid rgba(120,160,255,0.1);
    color: var(--text);
  }

  .user-list-close {
    background: none;
    border: none;
    color: var(--muted);
    font-size: 16px;
    cursor: pointer;
    line-height: 1;
    padding: 2px 6px;
  }
  .user-list-close:hover { color: var(--text); }

  .user-list-body {
    max-height: 380px;
    overflow-y: auto;
    padding: 8px 0;
  }

  .user-list-empty {
    text-align: center;
    color: var(--muted);
    padding: 24px;
    font-size: 14px;
  }

  .user-list-item {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 10px 18px;
    background: none;
    border: none;
    color: var(--text);
    cursor: pointer;
    text-align: left;
    transition: background 0.15s;
  }
  .user-list-item:hover { background: rgba(59,130,246,0.08); }

  .uli-avatar {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: rgba(59,130,246,0.15);
    color: var(--primary);
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 15px;
    flex-shrink: 0;
    overflow: hidden;
  }
  .uli-avatar img { width: 100%; height: 100%; object-fit: cover; }

  .uli-name {
    font-size: 14px;
    font-weight: 600;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .uli-nick { font-size: 12px; color: var(--muted); font-weight: 400; }
</style>
