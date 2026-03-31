<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from 'svelte';

  const dispatch = createEventDispatcher();

  let posts = [];
  let newPost = "";
  let imageFile;
  let comments = {};
  let showComments = {};
  let newComment = {};
  let commentImage = {};
  let commentSubmitting = {};
  let feedError = "";
  let isPosting = false;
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

  // Privacy
  let privacy = "public";
  let followers = [];
  let selectedViewers = [];
  let showViewerPicker = false;

  function handleFileChange(e) {
    imageFile = e.target.files[0];
  }

  async function loadPosts() {
    try {
      posts = await api("/posts");
      if (!Array.isArray(posts)) posts = [];
    } catch (e) {
      console.error(e);
      posts = [];
    }
  }

  async function loadFollowers() {
    try {
      followers = await api("/my-followers");
      if (!Array.isArray(followers)) followers = [];
    } catch (e) {
      console.error(e);
      followers = [];
    }
  }

  async function loadComments(postId) {
    try {
      comments[postId] = await api(`/comments?post_id=${postId}`);
    } catch (e) {
      console.error(e);
    }
  }

  function onPrivacyChange() {
    if (privacy === "private") {
      showViewerPicker = true;
      if (followers.length === 0) loadFollowers();
    } else {
      showViewerPicker = false;
      selectedViewers = [];
    }
  }

  function toggleViewer(id) {
    if (selectedViewers.includes(id)) {
      selectedViewers = selectedViewers.filter(v => v !== id);
    } else {
      selectedViewers = [...selectedViewers, id];
    }
  }

  async function createPost() {
    if (isPosting) return;
    if (!newPost.trim() && !imageFile) {
      feedError = "Write something or attach an image before posting.";
      return;
    }
    if (privacy === "private" && selectedViewers.length === 0) {
      feedError = "Select at least one follower for a private post.";
      return;
    }

    isPosting = true;
    feedError = "";

    try {
      const form = new FormData();
      form.append("content", newPost);
      form.append("privacy", privacy);
      if (privacy === "private") {
        form.append("viewers", selectedViewers.join(","));
      }
      if (imageFile) form.append("image", imageFile);

      await api("/posts", { method: "POST", body: form });
      newPost = "";
      imageFile = null;
      privacy = "public";
      selectedViewers = [];
      showViewerPicker = false;
      await loadPosts();
    } catch (e) {
      feedError = e.message || "Failed to publish post. Please try again.";
    } finally {
      isPosting = false;
    }
  }

  function toggleComments(postId) {
    showComments[postId] = !showComments[postId];
    if (showComments[postId]) {
      loadComments(postId);
    }
  }

  async function addComment(postId) {
    if ((!newComment[postId]?.trim() && !commentImage[postId]) || commentSubmitting[postId]) return;

    commentSubmitting[postId] = true;

    try {
      const form = new FormData();
      form.append("post_id", String(postId));
      form.append("content", newComment[postId] || "");
      if (commentImage[postId]) form.append("image", commentImage[postId]);
      await api("/comments", { method: "POST", body: form });
      newComment[postId] = "";
      commentImage[postId] = null;
      await loadComments(postId);
    } catch (e) {
      feedError = e.message || "Could not add your comment.";
    } finally {
      commentSubmitting[postId] = false;
    }
  }

  function privacyLabel(p) {
    if (p === "almost_private") return "🔒 Followers";
    if (p === "private") return "🔐 Selected";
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
    loadPosts();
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

<!-- Composer -->
<div class="composer">
  <div class="composer-avatar">
    <div class="avatar-circle">✦</div>
  </div>
  <div class="composer-body">
    <textarea
      bind:value={newPost}
      placeholder="What's happening?"
      class="composer-textarea"
      rows="3"
    ></textarea>

    <div class="composer-privacy">
      <button class="priv-btn" class:active={privacy === "public"} on:click={() => { privacy = "public"; onPrivacyChange(); }}>
        🌍 Public
      </button>
      <button class="priv-btn" class:active={privacy === "almost_private"} on:click={() => { privacy = "almost_private"; onPrivacyChange(); }}>
        🔒 Followers
      </button>
      <button class="priv-btn" class:active={privacy === "private"} on:click={() => { privacy = "private"; onPrivacyChange(); }}>
        🔐 Selected
      </button>
    </div>

    {#if showViewerPicker}
      <div class="viewer-picker">
        <p class="picker-label">Choose followers who can see this:</p>
        {#if followers.length === 0}
          <p class="picker-empty">You have no followers yet.</p>
        {:else}
          <div class="viewer-chips">
            {#each followers as f}
              <button
                class="viewer-chip"
                class:selected={selectedViewers.includes(f.id)}
                on:click={() => toggleViewer(f.id)}
              >
                {f.nickname || (f.firstName + " " + f.lastName)}
                {#if selectedViewers.includes(f.id)} ✓{/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>
    {/if}

    <div class="composer-footer">
      <label class="attach-btn" for="post-image">
        <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
          <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
        </svg>
        {imageFile ? imageFile.name : "Photo"}
      </label>
      <input id="post-image" type="file" accept="image/*,image/gif" on:change={handleFileChange} style="display:none" />
      <button on:click={createPost} class="post-btn" disabled={isPosting}>
        {isPosting ? "Posting..." : "Post"}
      </button>
    </div>

    {#if feedError}
      <p class="feed-error" role="alert">{feedError}</p>
    {/if}
  </div>
</div>

<!-- Posts -->
<div class="feed">
  {#each posts as post}
    <div class="post">
      <div class="post-left">
        <div class="post-avatar">
          {post.author.name.charAt(0).toUpperCase()}
        </div>
      </div>
      <div class="post-right">
        <div class="post-header">
          <span class="post-author">{post.author.name}</span>
          <span class="post-badge">{privacyLabel(post.privacy)}</span>
          <span class="post-time">{post.createdAt}</span>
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
              <img src={"http://localhost:8080/" + post.image} alt="Post" />
            </button>
          </div>
        {/if}

        <div class="post-actions">
          <button on:click={() => toggleComments(post.id)} class="action-btn">
            <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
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
                {#if comment.content}<span class="comment-text">{comment.content}</span>{/if}
                {#if comment.image}
                  <button type="button" class="comment-img-btn" on:click={() => openFocusedImage("http://localhost:8080/" + comment.image)}>
                    <img src={"http://localhost:8080/" + comment.image} alt="comment attachment" class="comment-img" />
                  </button>
                {/if}
                <span class="comment-time">{comment.createdAt}</span>
              </div>
            {/each}

            {#if commentImage[post.id]}
              <div class="comment-img-preview">
                <img src={URL.createObjectURL(commentImage[post.id])} alt="preview" />
                <button class="remove-preview" on:click={() => commentImage[post.id] = null}>✕</button>
              </div>
            {/if}

            <div class="comment-input-row">
              <label class="comment-attach" for="cimg-{post.id}" title="Attach image/GIF">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                  <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
                </svg>
              </label>
              <input id="cimg-{post.id}" type="file" accept="image/*,image/gif" style="display:none"
                on:change={(e) => { const t = /** @type {HTMLInputElement} */ (e.target); commentImage[post.id] = t.files[0]; t.value = ''; }} />
              <input
                bind:value={newComment[post.id]}
                placeholder="Add a comment..."
                class="comment-input"
                disabled={commentSubmitting[post.id]}
                on:keydown={(e) => e.key === 'Enter' && addComment(post.id)}
              />
              <button on:click={() => addComment(post.id)} class="comment-send" disabled={commentSubmitting[post.id]}>
                {commentSubmitting[post.id] ? "Sending..." : "Reply"}
              </button>
            </div>
          </div>
        {/if}
      </div>
    </div>
  {/each}

  {#if posts.length === 0}
    <div class="empty-feed">
      <p>No posts yet. Be the first to post something!</p>
    </div>
  {/if}
</div>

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
  .composer {
    display: flex;
    gap: 14px;
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-lg);
    padding: 20px;
    margin: 0 auto 18px;
    width: 100%;
    box-shadow: var(--card-shadow);
    animation: rise-in 340ms ease-out;
  }

  .composer-avatar {
    flex-shrink: 0;
  }

  .avatar-circle {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 1px solid rgba(59, 130, 246, 0.4);
    background: rgba(59, 130, 246, 0.08);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.05rem;
    font-weight: 700;
    text-shadow: 0 0 10px rgba(59, 130, 246, 0.4);
  }

  .composer-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .composer-textarea {
    width: 100%;
    padding: 12px 0;
    border: none;
    border-bottom: 1px solid #1d3146;
    border-radius: 0;
    font-size: 17px;
    font-family: inherit;
    color: var(--text);
    background: transparent;
    resize: none;
    outline: none;
    box-shadow: none;
    margin: 0;
  }

  .composer-textarea:focus {
    border-bottom-color: var(--primary);
    box-shadow: none;
    background: transparent;
  }

  .composer-textarea::placeholder {
    color: #67819c;
  }

  .composer-privacy {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .priv-btn {
    padding: 6px 14px;
    border: 1px solid #234057;
    border-radius: 999px;
    background: #0F141B;
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    transition: all 0.2s;
    width: auto;
  }

  .priv-btn:hover {
    border-color: var(--primary);
    color: var(--primary);
  }

  .priv-btn.active {
    border-color: rgba(59, 130, 246, 0.55);
    background: rgba(59, 130, 246, 0.14);
    color: var(--primary);
    box-shadow: inset 0 0 0 1px rgba(59, 130, 246, 0.15);
  }

  .viewer-picker {
    background: #0c1522;
    border: 1px solid #20374b;
    border-radius: var(--radius-sm);
    padding: 12px;
  }

  .picker-label {
    font-size: 12px;
    font-weight: 600;
    color: #a7c2dd;
    letter-spacing: 0.03em;
    margin: 0 0 8px 0;
    text-transform: uppercase;
  }

  .picker-empty {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  .viewer-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .viewer-chip {
    padding: 6px 12px;
    border: 1px solid rgba(255,255,255,0.06);
    border-radius: 999px;
    background: #0f1b2a;
    color: #9bb5cd;
    font-size: 12px;
    transition: all 0.2s;
    width: auto;
  }

  .viewer-chip.selected {
    background: rgba(59, 130, 246, 0.16);
    border-color: var(--primary);
    color: #c8fffb;
  }

  .composer-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid #1c3044;
    padding-top: 10px;
  }

  .attach-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    color: #8fb2ce;
    font-size: 13px;
    cursor: pointer;
    padding: 7px 12px;
    border: 1px solid transparent;
    border-radius: 999px;
    transition: all 0.2s;
    max-width: 170px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .attach-btn:hover {
    border-color: rgba(59, 130, 246, 0.32);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
  }

  .post-btn {
    padding: 9px 22px;
    border: none;
    border-radius: 999px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    font-size: 13px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    transition: transform 0.2s, box-shadow 0.2s;
    width: auto;
  }

  .post-btn:hover {
    transform: translateY(-1px);
    box-shadow: 0 0 18px var(--primary-glow);
  }

  .post-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
    box-shadow: none;
  }

  .feed-error {
    margin: 4px 0 0;
    padding: 9px 12px;
    border-radius: 8px;
    border: 1px solid rgba(255, 95, 103, 0.35);
    background: rgba(255, 95, 103, 0.12);
    color: #ffb3b9;
    font-size: 12px;
  }

  .feed {
    display: flex;
    flex-direction: column;
    gap: 0;
    width: 100%;
    margin: 0 auto;
  }

  .post {
    display: flex;
    gap: 12px;
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-md);
    padding: 18px;
    margin-bottom: 14px;
    transition: border-color 0.2s, transform 0.2s;
    box-shadow: var(--card-shadow);
  }

  .post:hover {
    border-color: rgba(120, 160, 255, 0.26);
    box-shadow: var(--card-shadow), 0 0 0 1px rgba(120, 160, 255, 0.14) inset;
    transform: translateY(-2px);
  }

  .post-left {
    flex-shrink: 0;
  }

  .post-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    border: 1px solid rgba(59, 130, 246, 0.4);
    background: rgba(59, 130, 246, 0.1);
    color: #E6EDF3;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1rem;
    font-weight: 700;
  }

  .post-right {
    flex: 1;
    min-width: 0;
  }

  .post-header {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 6px;
  }

  .post-author {
    font-weight: 700;
    color: #E6EDF3;
    font-size: 15px;
  }

  .post-badge {
    font-size: 11px;
    padding: 3px 10px 3px 8px;
    background: rgba(47, 107, 255, 0.1);
    border: 1px solid rgba(120, 160, 255, 0.2);
    border-radius: 999px;
    color: #9AA4AF;
    text-transform: uppercase;
    letter-spacing: 0.05em;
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

  .post-time {
    font-size: 12px;
    color: var(--muted);
    margin-left: auto;
  }

  .post-text {
    margin: 0 0 10px 0;
    font-size: 14px;
    line-height: 1.7;
    color: #d6e8f7;
    word-wrap: break-word;
  }

  .post-img-wrap {
    margin-bottom: 10px;
    border-radius: 14px;
    overflow: hidden;
    border: 1px solid rgba(120, 160, 255, 0.1);
    background: #08111c;
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: 0 12px 30px rgba(0, 0, 0, 0.32);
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

  .post-actions {
    display: flex;
    gap: 4px;
    margin-bottom: 4px;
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
    transition: all 0.2s;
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
    align-items: flex-start;
    padding: 6px 0;
    font-size: 13px;
    flex-wrap: wrap;
  }

  .comment-author {
    font-weight: 700;
    color: #E6EDF3;
  }

  .comment-text {
    color: #c4d9eb;
    flex: 1;
    word-wrap: break-word;
  }

  .comment-time {
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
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
    color: var(--text);
    margin: 0;
  }

  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-send {
    padding: 8px 14px;
    border: none;
    border-radius: 999px;
    background: rgba(59, 130, 246, 0.16);
    color: #E6EDF3;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    transition: background 0.2s;
    width: auto;
    white-space: nowrap;
  }

  .comment-send:hover {
    background: rgba(59, 130, 246, 0.24);
  }

  .comment-send:disabled,
  .comment-input:disabled {
    opacity: 0.65;
    cursor: not-allowed;
  }

  .comment-attach {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    flex-shrink: 0;
    border-radius: 50%;
    background: rgba(59, 130, 246, 0.1);
    border: 1px solid rgba(59, 130, 246, 0.25);
    color: var(--primary);
    cursor: pointer;
    transition: background 0.2s;
  }

  .comment-attach:hover {
    background: rgba(59, 130, 246, 0.2);
  }

  .comment-img-preview {
    position: relative;
    display: inline-block;
    margin: 6px 0 4px;
  }

  .comment-img-preview img {
    max-height: 120px;
    max-width: 220px;
    border-radius: 8px;
    border: 1px solid rgba(59, 130, 246, 0.3);
    display: block;
  }

  .remove-preview {
    position: absolute;
    top: -6px;
    right: -6px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: #e53e3e;
    color: #fff;
    border: none;
    font-size: 10px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
  }

  .comment-img-btn {
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    display: block;
    width: 100%;
  }

  .comment-img {
    max-height: 160px;
    max-width: 280px;
    border-radius: 8px;
    border: 1px solid rgba(59, 130, 246, 0.25);
    margin: 4px 0;
    display: block;
  }

  .empty-feed {
    text-align: center;
    padding: 56px 22px;
    color: var(--muted);
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-md);
    box-shadow: var(--card-shadow);
  }

  .empty-feed p {
    margin: 0;
    font-size: 15px;
  }

  @media (max-width: 640px) {
    .composer {
      border-radius: var(--radius-md);
      padding: 14px;
    }

    .post {
      border-radius: var(--radius-md);
      padding: 14px;
    }

    .post-btn,
    .comment-send {
      padding-inline: 14px;
    }
  }
</style>
