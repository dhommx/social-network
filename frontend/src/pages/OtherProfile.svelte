<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import Followbutton from "./followbutton.svelte";

  const dispatch = createEventDispatcher();

  export let userId;

  let user = null;
  let posts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let stats = { followers: 0, following: 0 };
  let isLoading = true;
  let userListModal = null;

  async function openFollowersList() {
    const list = await api("/followers-list?id=" + userId);
    userListModal = { title: "Followers", users: list };
  }

  async function openFollowingList() {
    const list = await api("/following-list?id=" + userId);
    userListModal = { title: "Following", users: list };
  }
  let postsError = "";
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

  async function loadProfile() {
    try {
      isLoading = true;
      const allUsers = await api("/users");
      user = allUsers.find(u => u.id == userId);
      if (!user) {
        user = null;
        return;
      }
      stats = await api("/follow-stats?id=" + userId);
      await loadPosts();
    } catch (e) {
      console.error("Failed to load profile:", e);
    } finally {
      isLoading = false;
    }
  }

  async function loadPosts() {
    try {
      posts = await api(`/myposts?id=${userId}`);
      postsError = "";
    } catch (e) {
      postsError = e.message || "This profile is private";
      posts = [];
    }
  }

  async function loadComments(postId) {
    try {
      comments[postId] = await api(`/comments?post_id=${postId}`);
    } catch (e) {
      console.error("Failed to load comments:", e);
    }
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

  function getPrivacyLabel(privacy) {
    if (privacy === "almost_private") return "🔒 Followers";
    if (privacy === "private") return "🔐 Selected";
    return "🌍 Public";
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
    loadProfile();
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

{#if isLoading}
  <div class="loading-state">
    <p>Loading profile...</p>
  </div>
{:else if !user}
  <div class="error-state">
    <h2>👤 User Not Found</h2>
    <p>This user doesn't exist</p>
    <button on:click={() => dispatch('back')} class="btn-back">← Go Back</button>
  </div>
{:else}
  <div class="other-profile">
    <!-- Profile Header -->
    <div class="profile-header">
      <div class="header-left">
        <div class="avatar">
          {#if user.avatar}
            <img src={"http://localhost:8080/" + user.avatar} alt="Avatar" />
          {:else}
            <div class="avatar-fallback">{user.firstName.charAt(0).toUpperCase()}</div>
          {/if}
        </div>
        <div class="profile-info">
          <h2 class="name">{user.firstName} {user.lastName}</h2>
          {#if user.nickname}
            <p class="handle">@{user.nickname}</p>
          {/if}
          {#if user.about}
            <p class="bio">{user.about}</p>
          {/if}
        </div>
      </div>
      <div class="header-right">
        <Followbutton targetId={user.id} />
        <button on:click={() => dispatch('back')} class="btn-back">← Back</button>
      </div>
    </div>

    <!-- Stats -->
    <div class="stats-row">
      <div class="stat">
        <strong>{posts.length}</strong>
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

    <!-- Posts -->
    <div class="posts-section">
      <h3>Posts</h3>
      {#if postsError}
        <div class="private-profile-msg">
          <p class="lock-icon">🔒</p>
          <p class="msg-title">This Profile is Private</p>
          <p class="msg-subtitle">Follow {user.firstName} to see their posts</p>
        </div>
      {:else if posts.length === 0}
        <p class="empty-posts">No posts yet</p>
      {:else}
        <div class="posts-list">
          {#each posts as post}
            <div class="post-card">
              <div class="post-header">
                <span class="post-author">{post.author.name}</span>
                <span class="post-privacy-badge">{getPrivacyLabel(post.privacy)}</span>
                <span class="post-date">{post.createdAt}</span>
              </div>

              {#if post.content}
                <p class="post-content">{post.content}</p>
              {/if}

              {#if post.image}
                <div class="post-image">
                  <button
                    type="button"
                    class="img-focus-btn"
                    on:click={() => openFocusedImage("http://localhost:8080/" + post.image)}
                    aria-label="Open image"
                  >
                    <img src={"http://localhost:8080/" + post.image} alt="Post" />
                  </button>
                </div>
              {/if}

              <div class="post-actions">
                <button on:click={() => toggleComments(post.id)} class="action-btn">
                  💬 Comment
                </button>
              </div>

              {#if showComments[post.id]}
                <div class="comments-section">
                  {#if comments[post.id] && comments[post.id].length > 0}
                    <div class="comments-list">
                      {#each comments[post.id] as comment}
                        <div class="comment">
                          <span class="comment-author">{comment.author}</span>
                          <span class="comment-text">{comment.content}</span>
                        </div>
                      {/each}
                    </div>
                  {/if}
                  <div class="comment-input-row">
                    <input
                      type="text"
                      bind:value={newComment[post.id]}
                      placeholder="Add a comment..."
                      class="comment-input"
                    />
                    <button on:click={() => addComment(post.id)} class="comment-btn">Post</button>
                  </div>
                </div>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>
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
  .other-profile {
    width: 100%;
    max-width: 740px;
    margin: 0 auto;
  }

  .loading-state,
  .error-state,
  .profile-header,
  .stat,
  .posts-section,
  .post-card,
  .comment {
    background: var(--glass-bg);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-lg);
  }

  .loading-state,
  .error-state {
    padding: 34px 20px;
    text-align: center;
    border-radius: var(--radius-md);
  }

  .error-state h2 {
    margin: 0 0 10px;
    color: #ffb4ba;
    font-size: 1.3rem;
  }

  .error-state p {
    color: var(--muted);
    margin: 0 0 18px;
  }

  .btn-back {
    padding: 8px 14px;
    border: 1px solid rgba(59, 130, 246, 0.36);
    background: rgba(59, 130, 246, 0.09);
    color: var(--primary);
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .btn-back:hover {
    background: rgba(59, 130, 246, 0.16);
  }

  .profile-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 20px;
    border-radius: var(--radius-md);
    padding: 20px;
    margin-bottom: 16px;
  }

  .header-left {
    display: flex;
    gap: 16px;
    flex: 1;
  }

  .avatar {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    border: 2px solid rgba(59, 130, 246, 0.35);
    background: rgba(59, 130, 246, 0.12);
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-fallback {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #E6EDF3;
    font-size: 2rem;
    font-weight: 700;
  }

  .profile-info {
    flex: 1;
  }

  .name {
    margin: 0 0 4px;
    font-size: 1.45rem;
    color: #E6EDF3;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .handle {
    margin: 0 0 8px;
    color: var(--muted);
    font-size: 13px;
  }

  .bio {
    margin: 0;
    color: #E6EDF3;
    font-size: 14px;
    line-height: 1.5;
  }

  .header-right {
    display: flex;
    gap: 8px;
    flex-direction: column;
  }

  .stats-row {
    display: flex;
    gap: 12px;
    margin-bottom: 16px;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    border-radius: 12px;
    padding: 14px;
    flex: 1;
  }

  .stat strong {
    font-size: 1.3rem;
    color: #ebf5ff;
  }

  .stat span {
    font-size: 11px;
    color: #88a3bc;
    margin-top: 4px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .posts-section {
    border-radius: var(--radius-md);
    padding: 16px;
  }

  .posts-section h3 {
    margin: 0 0 14px;
    font-size: 1.05rem;
    color: #E6EDF3;
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .empty-posts {
    text-align: center;
    color: var(--muted);
    padding: 20px;
    margin: 0;
  }

  .private-profile-msg {
    text-align: center;
    padding: 34px 20px;
  }

  .lock-icon {
    font-size: 2.6rem;
    margin: 0 0 10px;
  }

  .msg-title {
    font-size: 1.05rem;
    font-weight: 700;
    color: #E6EDF3;
    margin: 0 0 8px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .msg-subtitle {
    font-size: 14px;
    color: var(--muted);
    margin: 0;
  }

  .posts-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .post-card {
    border-radius: 12px;
    padding: 14px;
  }

  .post-header {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-bottom: 12px;
    font-size: 13px;
  }

  .post-author {
    font-weight: 700;
    color: #E6EDF3;
  }

  .post-privacy-badge {
    background: #0F141B;
    border: 1px solid rgba(255,255,255,0.06);
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 11px;
    color: #9AA4AF;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .post-date {
    color: var(--muted);
    font-size: 11px;
    margin-left: auto;
  }

  .post-content {
    margin: 0 0 12px;
    color: #E6EDF3;
    line-height: 1.5;
    font-size: 14px;
  }

  .post-image {
    margin: 12px 0;
    border-radius: 8px;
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

  .post-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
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

  .post-actions {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }

  .action-btn {
    padding: 6px 12px;
    background: transparent;
    border: 1px solid rgba(255,255,255,0.06);
    border-radius: 20px;
    cursor: pointer;
    font-size: 12px;
    color: #9bb5cd;
    transition: all 0.2s;
  }

  .action-btn:hover {
    border-color: rgba(59, 130, 246, 0.36);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
  }

  .comments-section {
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid #1d3248;
  }

  .comments-list {
    margin-bottom: 12px;
  }

  .comment {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 8px;
    padding: 8px;
    border-radius: 8px;
  }

  .comment-author {
    font-weight: 600;
    font-size: 12px;
    color: #E6EDF3;
  }

  .comment-text {
    font-size: 13px;
    color: #b9cfe3;
  }

  .comment-input-row {
    display: flex;
    gap: 8px;
  }

  .comment-input {
    flex: 1;
    padding: 8px 12px;
    border: 1.5px solid rgba(255,255,255,0.06);
    border-radius: 20px;
    font-size: 13px;
    outline: none;
    background: #0F141B;
    color: #E6EDF3;
  }

  .comment-input:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-btn {
    padding: 8px 14px;
    background: rgba(59, 130, 246, 0.16);
    color: #E6EDF3;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .comment-btn:hover {
    background: rgba(59, 130, 246, 0.24);
  }

  @media (max-width: 700px) {
    .profile-header {
      flex-direction: column;
      align-items: flex-start;
    }

    .stats-row {
      gap: 8px;
    }

    .header-right {
      width: 100%;
      flex-direction: row;
      justify-content: flex-start;
      flex-wrap: wrap;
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