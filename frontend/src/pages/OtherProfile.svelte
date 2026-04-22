<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import { showAlert, showConfirm } from "../stores/dialogStore.js";
  import Followbutton from "./followbutton.svelte";
  import ImageLightbox from "../components/ImageLightbox.svelte";
  import VideoPlayer from "../components/VideoPlayer.svelte";

  const dispatch = createEventDispatcher();

  export let userId;

  let me = null;
  let user = null;
  let posts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let commentImage = {};
  let commentImageError = {};
  let commentSubmitting = {};

  const ALLOWED_COMMENT_IMAGE_TYPES = ["image/jpeg", "image/png", "image/gif"];
  const MAX_COMMENT_IMAGE_SIZE = 20 * 1024 * 1024;
  const COMMENT_MAX = 200;

  function validateCommentImage(file) {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => { URL.revokeObjectURL(url); resolve(); };
      img.onerror = () => { URL.revokeObjectURL(url); reject(new Error("Invalid image file.")); };
      img.src = url;
    });
  }

  async function handleCommentImageChange(postId, e) {
    commentImageError = { ...commentImageError, [postId]: "" };
    const t = /** @type {HTMLInputElement} */ (e.target);
    const file = t.files[0];
    t.value = "";
    if (!file) return;
    if (!ALLOWED_COMMENT_IMAGE_TYPES.includes(file.type)) {
      commentImageError = { ...commentImageError, [postId]: "Only JPG, PNG, or GIF files are allowed." };
      return;
    }
    if (file.size > MAX_COMMENT_IMAGE_SIZE) {
      commentImageError = { ...commentImageError, [postId]: "File must be 20MB or less." };
      return;
    }
    try {
      await validateCommentImage(file);
      commentImage = { ...commentImage, [postId]: file };
    } catch {
      commentImageError = { ...commentImageError, [postId]: "Invalid image file." };
    }
  }
  let expandedPosts = {};
  let stats = { followers: 0, following: 0 };
  let isLoading = true;
  let userListModal = null;
  let isProfilePrivate = false;
  let lastLoadedId = null;
  const POST_PREVIEW_LIMIT = 150;

  async function openFollowersList() {
    if (isProfilePrivate) return;
    const targetId = user?.id ?? userId;
    const list = await api("/followers-list?id=" + targetId);
    userListModal = { title: "Followers", users: list };
  }

  async function openFollowingList() {
    if (isProfilePrivate) return;
    const targetId = user?.id ?? userId;
    const list = await api("/following-list?id=" + targetId);
    userListModal = { title: "Following", users: list };
  }
  let postsError = "";
  let lightbox;

  async function loadProfile() {
    try {
      isLoading = true;
      user = await api("/user?id=" + userId);
      stats = await api("/follow-stats?id=" + userId);
      await loadPosts();
    } catch (e) {
      user = null;
      console.error("Failed to load profile:", e);
    } finally {
      isLoading = false;
    }
  }

  async function loadPosts() {
    try {
      posts = await api(`/myposts?id=${userId}`);
      postsError = "";
      expandedPosts = {};
    } catch (e) {
      postsError = e.message || "This profile is private";
      posts = [];
      expandedPosts = {};
    }
  }

  $: isProfilePrivate = Boolean(postsError && postsError.toLowerCase().includes("private"));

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

  async function toggleLike(postIndex, type) {
    if (postIndex < 0 || postIndex >= posts.length) return;

    const post = posts[postIndex];
    const currentLikeType = post.userLikeType;

    // Optimistic update
    if (currentLikeType === type) {
      // Remove like
      if (type === 'like') post.likes--;
      else post.dislikes--;
      post.userLikeType = "";
    } else {
      // Add or change like
      if (currentLikeType === 'like') post.likes--;
      else if (currentLikeType === 'dislike') post.dislikes--;

      if (type === 'like') post.likes++;
      else post.dislikes++;
      post.userLikeType = type;
    }

    try {
      if (currentLikeType === type) {
        // Remove like
        await api("/post-like", {
          method: "DELETE",
          body: JSON.stringify({ post_id: post.id, type })
        });
      } else {
        // Add or change like
        await api("/post-like", {
          method: "POST",
          body: JSON.stringify({ post_id: post.id, type })
        });
      }
      // Update the specific post
      posts[postIndex] = posts[postIndex];
    } catch (e) {
      // Revert optimistic update
      post.userLikeType = currentLikeType;
      if (currentLikeType === 'like') post.likes++;
      else if (currentLikeType === 'dislike') post.dislikes++;
      else {
        if (type === 'like') post.likes--;
        else post.dislikes--;
      }
      console.error("Failed to update like:", e);
    }
  }

  async function addComment(postId) {
    const text = newComment[postId] || "";
    if ((!text.trim() && !commentImage[postId]) || commentSubmitting[postId]) return;
    if (text.length > COMMENT_MAX) return;

    commentSubmitting[postId] = true;

    try {
      const form = new FormData();
      form.append("post_id", String(postId));
      form.append("content", newComment[postId] || "");
      if (commentImage[postId]) form.append("image", commentImage[postId]);
      await api("/comments", { method: "POST", body: form });
      newComment[postId] = "";
      commentImage[postId] = null;
      
      // Increment comment count
      const postIndex = posts.findIndex(p => p.id === postId);
      if (postIndex !== -1) {
        posts[postIndex].commentCount++;
      }
      
      await loadComments(postId);
    } catch (e) {
      showAlert(e.message || "Could not add your comment.");
    } finally {
      commentSubmitting[postId] = false;
    }
  }

  function privacyLabel(p) {
    if (p === "almost_private") return "Followers";
    if (p === "private") return "Selected";
    return "Public";
  }

  function privacyIcon(p) {
    if (p === "almost_private") return "🔒";
    if (p === "private") return "🔐";
    return "🌍";
  }

  function initial(name) {
    return (name || "?").charAt(0).toUpperCase();
  }

  async function deleteComment(commentId, postId) {
    const confirmed = await showConfirm("Delete this comment?", () => {}, () => {}, "Delete Comment");
    if (!confirmed) return;
    try {
      await api(`/comments?id=${commentId}`, { method: "DELETE" });
      const postIndex = posts.findIndex(p => p.id === postId);
      if (postIndex !== -1) posts[postIndex].commentCount--;
      await loadComments(postId);
    } catch (e) {
      showAlert(e.message || "Could not delete comment.");
    }
  }

  function isLongPost(content) {
    return typeof content === "string" && content.length > POST_PREVIEW_LIMIT;
  }

  function postKey(post, index) {
    return post?.id ?? `idx-${index}`;
  }

  function displayedPostContent(post, index) {
    const content = post?.content || "";
    const key = postKey(post, index);
    if (!isLongPost(content) || expandedPosts[key]) return content;
    return content.slice(0, POST_PREVIEW_LIMIT).trimEnd() + "...";
  }

  function togglePostExpanded(post, index) {
    const key = postKey(post, index);
    expandedPosts = { ...expandedPosts, [key]: !expandedPosts[key] };
  }

  function getPostMedia(post) {
    const media = Array.isArray(post?.media) ? post.media : [];
    if (media.length > 0) return media;
    if (post?.image) return [{ url: post.image, type: "image" }];
    return [];
  }

  $: if (userId && userId !== lastLoadedId) {
    lastLoadedId = userId;
    userListModal = null;
    postsError = "";
    loadProfile();
  }

  onMount(() => {
    api("/me").then(u => me = u).catch(() => {});
    if (userId && userId !== lastLoadedId) {
      lastLoadedId = userId;
      loadProfile();
    }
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
    <div class="page-actions">
      <button on:click={() => dispatch('back')} class="btn-back">← Back</button>
    </div>

    <!-- Profile Header -->
    <div class="profile-header">
      <div class="header-left">
        <div class="avatar">
          {#if user.avatar}
            <img src={fileUrl(user.avatar)} alt="Avatar" />
          {:else}
            <div class="avatar-fallback">{user.firstName.charAt(0).toUpperCase()}</div>
          {/if}
        </div>
        <div class="profile-info">
          <h2 class="name">{user.firstName} {user.lastName}</h2>
          {#if user.username || user.nickname}
            <p class="handle">@{user.username || user.nickname}</p>
          {/if}
          {#if user.username && user.nickname && user.nickname !== user.username}
            <p class="handle-secondary">Nickname: {user.nickname}</p>
          {/if}
          {#if user.about}
            <p class="bio">{user.about}</p>
          {/if}
        </div>
      </div>
      <div class="header-right">
        <Followbutton targetId={user.id} />
      </div>
    </div>

    <!-- Stats -->
    <div class="stats-row">
      <div class="stat">
        <strong>{posts.length}</strong>
        <span>Posts</span>
      </div>
      <button class="stat stat-btn" on:click={openFollowersList} disabled={isProfilePrivate}>
        <strong>{stats.followers}</strong>
        <span>Followers</span>
      </button>
      <button class="stat stat-btn" on:click={openFollowingList} disabled={isProfilePrivate}>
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
        {#each posts as post, index (postKey(post, index))}
          <article class="post">
            <div class="post-side">
              <div class="post-avatar">
                {#if post.author.avatar}
                  <img src={fileUrl(post.author.avatar)} alt={post.author.name} />
                {:else}
                  <span>{initial(post.author.name)}</span>
                {/if}
              </div>
              <div class="post-thread-line"></div>
            </div>

            <div class="post-body">
              <div class="post-header">
                <div class="post-author-block">
                  <span class="post-author">{post.author.name}</span>
                  <span class="post-meta-sep">·</span>
                  <span class="post-time">{post.createdAt}</span>
                </div>
                <span class="post-badge">
                  <span class="badge-icon">{privacyIcon(post.privacy)}</span>
                  {privacyLabel(post.privacy)}
                </span>
              </div>

              {#if post.content}
                <p class="post-text whitespace-pre-wrap">{displayedPostContent(post, index)}</p>
                {#if isLongPost(post.content)}
                  <button type="button" class="show-more-btn" on:click={() => togglePostExpanded(post, index)}>
                    {expandedPosts[postKey(post, index)] ? "Show less ↑" : "Show more ↓"}
                  </button>
                {/if}
              {/if}

              {#if getPostMedia(post).length > 0}
                <div class="post-media-grid" class:single={getPostMedia(post).length === 1}>
                  {#each getPostMedia(post) as media}
                    <div class="post-img-wrap">
                      {#if media.type === "video"}
                        <VideoPlayer src={fileUrl(media.url)} />
                      {:else}
                        <button
                          type="button"
                          class="img-focus-btn"
                          on:click={() => lightbox?.open(fileUrl(media.url))}
                          aria-label="Open image"
                        >
                          <img src={fileUrl(media.url)} alt="Post" />
                        </button>
                      {/if}
                    </div>
                  {/each}
                </div>
              {/if}

              <div class="post-actions">
                <button on:click={() => toggleLike(index, 'like')} class="action-btn" class:active={post.userLikeType === 'like'}>
                  <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                    <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
                  </svg>
                  {post.likes > 0 ? post.likes : 'Like'}
                </button>
                <button on:click={() => toggleLike(index, 'dislike')} class="action-btn" class:active={post.userLikeType === 'dislike'}>
                  <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                    <path d="M12 2.65L13.45 4C18.6 8.14 22 11.22 22 15.5 22 18.58 19.58 21 16.5 21c-1.74 0-3.41-.81-4.5-2.09C11.91 20.19 10.24 21 8.5 21 5.42 21 3 18.58 3 15.5c0-3.78 3.4-6.86 8.55-11.54L12 2.65z"/>
                  </svg>
                  {post.dislikes > 0 ? post.dislikes : 'Dislike'}
                </button>
                <button on:click={() => toggleComments(post.id)} class="action-btn" class:active={showComments[post.id]}>
                  <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                    <path d="M21.99 4c0-1.1-.89-2-1.99-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h14l4 4-.01-18z"/>
                  </svg>
                  {#if post.commentCount > 0}
                    {post.commentCount} {post.commentCount === 1 ? "comment" : "comments"}
                  {:else}
                    Comment
                  {/if}
                </button>
              </div>

              {#if showComments[post.id]}
                <div class="comments-section">
                  {#if comments[post.id]?.length}
                    <div class="comments-list">
                      {#each comments[post.id] as comment}
                        <div class="comment">
                          <div class="comment-avatar">
                            {#if comment.avatar}
                              <img src={fileUrl(comment.avatar)} alt={comment.author} />
                            {:else}
                              <span>{initial(comment.author)}</span>
                            {/if}
                          </div>
                          <div class="comment-content">
                            <div class="comment-top">
                              <span class="comment-author">{comment.author}</span>
                              <span class="comment-time">{comment.createdAt}</span>
                              {#if me?.id === comment.authorId || me?.id === post.author.id}
                                <button class="btn-delete-comment" on:click={() => deleteComment(comment.id, post.id)} title="Delete comment" aria-label="Delete comment">
                                  <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor">
                                    <path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"/>
                                  </svg>
                                </button>
                              {/if}
                            </div>
                            {#if comment.content}
                              <p class="comment-text">{comment.content}</p>
                            {/if}
                            {#if comment.image}
                              <button type="button" class="comment-img-btn" on:click={() => lightbox?.open(fileUrl(comment.image))}>
                                <img src={fileUrl(comment.image)} alt="comment attachment" class="comment-img" />
                              </button>
                            {/if}
                          </div>
                        </div>
                      {/each}
                    </div>
                  {:else}
                    <p class="no-comments">No comments yet. Be the first!</p>
                  {/if}

                  {#if commentImageError[post.id]}
                    <p class="comment-img-error">{commentImageError[post.id]}</p>
                  {/if}
                  {#if commentImage[post.id]}
                    <div class="comment-img-preview">
                      <img src={URL.createObjectURL(commentImage[post.id])} alt="preview" />
                      <button class="remove-preview" on:click={() => commentImage[post.id] = null}>✕</button>
                    </div>
                  {/if}

                  <div class="comment-composer">
                    <label class="comment-attach" for="cimg-{post.id}" title="Attach image">
                      <svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor">
                        <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
                      </svg>
                    </label>
                    <input id="cimg-{post.id}" type="file" accept=".jpg,.jpeg,.png,.gif,image/jpeg,image/png,image/gif" style="display:none"
                      on:change={(e) => handleCommentImageChange(post.id, e)} />
                    <input
                      bind:value={newComment[post.id]}
                      placeholder="Write a comment…"
                      class="comment-input"
                      class:comment-input-over={(newComment[post.id] || '').length > COMMENT_MAX}
                      disabled={commentSubmitting[post.id]}
                      on:keydown={(e) => e.key === 'Enter' && addComment(post.id)}
                    />
                    <button on:click={() => addComment(post.id)} class="comment-send"
                      disabled={commentSubmitting[post.id] || (newComment[post.id] || '').length > COMMENT_MAX}>
                      {#if commentSubmitting[post.id]}
                        <span class="sending-dot"></span>
                      {:else}
                        <svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor"><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"/></svg>
                      {/if}
                    </button>
                  </div>
                  <div class="comment-counter-row">
                    {#if (newComment[post.id] || '').length > COMMENT_MAX}
                      <span class="comment-over-msg">Max {COMMENT_MAX} characters</span>
                    {:else}
                      <span></span>
                    {/if}
                    <span class="comment-counter" class:comment-counter-over={(newComment[post.id] || '').length > COMMENT_MAX}>
                      {(newComment[post.id] || '').length}/{COMMENT_MAX}
                    </span>
                  </div>
                </div>
              {/if}
            </div>
          </article>
        {/each}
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
                <img src={fileUrl(u.avatar)} alt="avatar" />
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

<ImageLightbox bind:this={lightbox} />

<style>
  .other-profile {
    width: 100%;
    max-width: 680px;
    margin: 0 auto;
  }

  .page-actions {
    display: flex;
    justify-content: flex-end;
    margin-bottom: 10px;
  }

  .loading-state,
  .error-state,
  .profile-header,
  .stat {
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
    color: var(--danger);
    font-size: 1.3rem;
  }

  .error-state p {
    color: var(--muted);
    margin: 0 0 18px;
  }

  .btn-back {
    padding: 8px 14px;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .btn-back:hover {
    background: var(--nav-active-bg);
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
    border: 2px solid var(--primary-border);
    background: var(--primary-subtle);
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
    color: var(--primary);
    font-size: 2rem;
    font-weight: 700;
  }

  .profile-info {
    flex: 1;
    min-width: 0;
  }

  .name {
    margin: 0 0 4px;
    font-size: 1.45rem;
    color: var(--text);
    text-transform: uppercase;
    letter-spacing: 0.03em;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .handle {
    margin: 0 0 8px;
    color: var(--muted);
    font-size: 13px;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .handle-secondary {
    margin: -4px 0 8px;
    color: var(--text-2);
    font-size: 12px;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .bio {
    margin: 0;
    color: var(--text-2);
    font-size: 14px;
    line-height: 1.5;
    word-break: break-word;
    overflow-wrap: anywhere;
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
    align-items: stretch;
  }

  .stat {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    min-height: 92px;
    background: var(--card-bg-solid);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 14px;
    flex: 1;
  }

  .stat strong {
    font-size: 1.3rem;
    color: var(--text);
  }

  .stat span {
    font-size: 11px;
    color: var(--muted);
    margin-top: 4px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .posts-section {
    padding: 0;
  }

  .posts-section h3 {
    margin: 0 0 14px;
    font-size: 11px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 700;
    padding-left: 2px;
  }

  /* ─── Post card (Feed-style) ─── */
  .post {
    display: flex;
    gap: 12px;
    padding: 20px 20px 0;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    margin-bottom: 10px;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
    transition: border-color 0.2s, box-shadow 0.2s;
    box-shadow: var(--card-shadow);
    overflow: hidden;
  }

  .post:hover {
    border-color: var(--card-hover-border);
    box-shadow: var(--shadow-lg);
  }

  .post-side {
    display: flex;
    flex-direction: column;
    align-items: center;
    flex-shrink: 0;
    padding-bottom: 16px;
  }

  .post-avatar {
    width: 46px;
    height: 46px;
    border-radius: 50%;
    border: 2px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.1rem;
    font-weight: 800;
    overflow: hidden;
    flex-shrink: 0;
  }

  .post-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .post-thread-line {
    flex: 1;
    width: 2px;
    background: var(--border-subtle);
    margin-top: 8px;
    border-radius: 999px;
    min-height: 16px;
  }

  .post-body {
    flex: 1;
    min-width: 0;
    padding-bottom: 4px;
  }

  .post-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 8px;
  }

  .post-author-block {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    flex: 1;
  }

  .post-author {
    font-weight: 700;
    color: var(--text);
    font-size: 15px;
    line-height: 1.2;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .post-meta-sep {
    color: var(--muted-2);
    font-size: 13px;
  }

  .post-time {
    font-size: 12px;
    color: var(--muted);
  }

  .post-badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 10px;
    padding: 3px 9px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--muted);
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    white-space: nowrap;
    flex-shrink: 0;
  }

  .badge-icon {
    font-size: 11px;
    line-height: 1;
  }

  .post-text {
    margin: 0 0 12px;
    font-size: 14.5px;
    line-height: 1.72;
    color: var(--text-2);
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .post-media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
    gap: 6px;
    margin-bottom: 12px;
    border-radius: 12px;
    overflow: hidden;
  }

  .post-media-grid.single { grid-template-columns: 1fr; }

  .post-img-wrap {
    aspect-ratio: 16 / 10;
    overflow: hidden;
    background: var(--bg-elevated);
    position: relative;
  }

  .post-img-wrap:only-child { border-radius: 12px; }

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
    cursor: zoom-in;
    transition: transform 0.35s ease;
  }

  .post-img-wrap:hover img { transform: scale(1.04); }

  .post-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    padding: 4px 0 12px;
    border-top: 1px solid var(--border-subtle);
    margin-top: 8px;
  }

  .action-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 14px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    transition: all 0.18s;
    cursor: pointer;
    width: auto;
  }

  .action-btn:hover,
  .action-btn.active {
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
  }

  .show-more-btn {
    border: none;
    background: transparent;
    color: var(--primary);
    padding: 0;
    margin: -6px 0 10px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: color 0.15s;
  }

  .show-more-btn:hover { color: var(--primary-strong); }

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
    color: var(--text);
    margin: 0 0 8px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .msg-subtitle {
    font-size: 14px;
    color: var(--muted);
    margin: 0;
  }

  /* ─── Comments ─── */
  .comments-section {
    padding: 12px 0 16px;
    border-top: 1px solid var(--border-subtle);
    margin-top: 0;
  }

  .comments-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-bottom: 14px;
  }

  .comment {
    display: flex;
    gap: 10px;
    align-items: flex-start;
  }

  .comment-avatar {
    width: 30px;
    height: 30px;
    border-radius: 50%;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text-2);
    font-size: 0.75rem;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .comment-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .comment-content {
    flex: 1;
    min-width: 0;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 0 12px 12px 12px;
    padding: 8px 12px;
  }

  .comment-top {
    display: flex;
    align-items: baseline;
    gap: 8px;
    margin-bottom: 3px;
  }

  .comment-author {
    font-weight: 700;
    font-size: 12px;
    color: var(--text);
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .comment-time {
    font-size: 10px;
    color: var(--muted-2);
    margin-left: auto;
    white-space: nowrap;
  }

  .comment-text {
    margin: 0;
    font-size: 13px;
    color: var(--text-2);
    line-height: 1.5;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .no-comments {
    font-size: 13px;
    color: var(--muted);
    margin: 0 0 12px;
    text-align: center;
  }

  .btn-delete-comment {
    margin-left: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border-radius: 4px;
    border: none;
    background: transparent;
    color: transparent;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
    flex-shrink: 0;
  }

  .comment:hover .btn-delete-comment { color: var(--muted); }
  .btn-delete-comment:hover { background: var(--danger-subtle); color: var(--danger) !important; }

  /* ─── Comment composer ─── */
  .comment-composer {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-top: 4px;
  }

  .comment-attach {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    flex-shrink: 0;
    border-radius: 50%;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
    cursor: pointer;
    transition: all 0.18s;
  }

  .comment-attach:hover {
    background: var(--primary-subtle);
    border-color: var(--primary-border);
    color: var(--primary);
  }

  .comment-input {
    flex: 1;
    padding: 8px 14px;
    border: 1.5px solid var(--input-border);
    border-radius: 999px;
    font-size: 13px;
    font-family: inherit;
    background: var(--input-bg);
    color: var(--text);
    margin: 0;
    transition: border-color 0.2s, box-shadow 0.2s;
  }

  .comment-input::placeholder { color: var(--placeholder); }

  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-input:disabled { opacity: 0.55; cursor: not-allowed; }

  .comment-input-over { border-color: var(--danger) !important; }

  .comment-counter-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 2px 4px 0;
  }

  .comment-counter { font-size: 11px; color: var(--muted); }
  .comment-counter-over { color: var(--danger); font-weight: 600; }
  .comment-over-msg { font-size: 11px; color: var(--danger); font-weight: 500; }

  .comment-send {
    width: 34px;
    height: 34px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    border-radius: 50%;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    cursor: pointer;
    transition: transform 0.18s, box-shadow 0.18s;
    padding: 0;
  }

  .comment-send:hover {
    transform: scale(1.08);
    box-shadow: 0 4px 14px var(--primary-glow);
  }

  .comment-send:disabled { opacity: 0.5; cursor: not-allowed; transform: none; box-shadow: none; }

  .sending-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    border: 2px solid currentColor;
    border-top-color: transparent;
    animation: spin 0.6s linear infinite;
  }

  @keyframes spin { to { transform: rotate(360deg); } }

  .comment-img-error {
    margin: 0 0 4px 0;
    font-size: 11px;
    color: var(--danger);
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
    border: 1px solid var(--primary-border);
    display: block;
  }

  .remove-preview {
    position: absolute;
    top: -6px;
    right: -6px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: var(--danger);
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
    border: 1px solid var(--primary-border);
    margin: 4px 0;
    display: block;
  }

  .comment-time {
    font-size: 11px;
    color: var(--muted);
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
    cursor: pointer;
    width: 100%;
    transition: transform 0.15s, border-color 0.15s;
  }

  .stat-btn:hover {
    transform: translateY(-1px);
    border-color: var(--primary-border);
  }

  .stat-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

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
    background: var(--glass-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid var(--border);
    border-radius: 14px;
    box-shadow: var(--shadow-xl);
    overflow: hidden;
    animation: rise-in 0.18s ease;
  }

  .user-list-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 18px;
    font-weight: 700;
    font-size: 15px;
    border-bottom: 1px solid var(--border-subtle);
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
  .user-list-item:hover { background: var(--nav-hover-bg); }

  .uli-avatar {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: var(--primary-subtle);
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
    min-width: 0;
    word-break: break-word;
    overflow-wrap: anywhere;
  }
  .uli-nick { font-size: 12px; color: var(--muted); font-weight: 400; }
</style>