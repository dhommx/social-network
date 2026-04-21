<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import Followbutton from "./followbutton.svelte";
  import ImageLightbox from "../components/ImageLightbox.svelte";

  const dispatch = createEventDispatcher();

  export let userId;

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
      
      // Increment comment count
      const postIndex = posts.findIndex(p => p.id === postId);
      if (postIndex !== -1) {
        posts[postIndex].commentCount++;
      }
      
      await loadComments(postId);
    } catch (e) {
      alert(e.message || "Could not add your comment.");
    } finally {
      commentSubmitting[postId] = false;
    }
  }

  function getPrivacyLabel(privacy) {
    if (privacy === "almost_private") return "🔒 Followers";
    if (privacy === "private") return "🔐 Selected";
    return "🌍 Public";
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
        <div class="posts-list">
          {#each posts as post, index (postKey(post, index))}
            <div class="post-card">
              <div class="post-header">
                <span class="post-author">{post.author.name}</span>
                <span class="post-privacy-badge">{getPrivacyLabel(post.privacy)}</span>
                <span class="post-date">{post.createdAt}</span>
              </div>

              {#if post.content}
                <p class="post-content whitespace-pre-wrap">{displayedPostContent(post, index)}</p>
                {#if isLongPost(post.content)}
                  <button type="button" class="show-more-btn" on:click={() => togglePostExpanded(post, index)}>
                    {expandedPosts[postKey(post, index)] ? "Show less" : "Show all"}
                  </button>
                {/if}
              {/if}

              {#if getPostMedia(post).length > 0}
                <div class="post-media-grid" class:single={getPostMedia(post).length === 1}>
                  {#each getPostMedia(post) as media}
                    <div class="post-image">
                      {#if media.type === "video"}
                        <!-- svelte-ignore a11y_media_has_caption -->
                        <video controls preload="metadata" src={fileUrl(media.url)}></video>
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
                <button on:click={() => toggleComments(post.id)} class="action-btn">
                  {#if post.commentCount > 0}
                    💬 {post.commentCount} {post.commentCount === 1 ? "comment" : "comments"}
                  {:else}
                    💬 Comment
                  {/if}
                </button>
              </div>

              {#if showComments[post.id]}
                <div class="comments-section">
                  {#if comments[post.id] && comments[post.id].length > 0}
                    <div class="comments-list">
                      {#each comments[post.id] as comment}
                        <div class="comment">
                          <span class="comment-author">{comment.author}</span>
                          {#if comment.content}
                            <span class="comment-text">{comment.content}</span>
                          {/if}
                          {#if comment.image}
                            <button type="button" class="comment-img-btn" on:click={() => lightbox?.open(fileUrl(comment.image))}>
                              <img src={fileUrl(comment.image)} alt="comment attachment" class="comment-img" />
                            </button>
                          {/if}
                          {#if comment.createdAt}
                            <span class="comment-time">{comment.createdAt}</span>
                          {/if}
                        </div>
                      {/each}
                    </div>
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
                  <div class="comment-input-row">
                    <label class="comment-attach" for="cimg-{post.id}" title="Attach image/GIF">
                      <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                        <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
                      </svg>
                    </label>
                    <input id="cimg-{post.id}" type="file" accept=".jpg,.jpeg,.png,.gif,image/jpeg,image/png,image/gif" style="display:none"
                      on:change={(e) => handleCommentImageChange(post.id, e)} />
                    <input
                      type="text"
                      bind:value={newComment[post.id]}
                      placeholder="Add a comment..."
                      class="comment-input"
                      disabled={commentSubmitting[post.id]}
                      on:keydown={(e) => e.key === 'Enter' && addComment(post.id)}
                    />
                    <button on:click={() => addComment(post.id)} class="comment-btn" disabled={commentSubmitting[post.id]}>
                      {commentSubmitting[post.id] ? "Sending..." : "Post"}
                    </button>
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
    max-width: 740px;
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
  }

  .name {
    margin: 0 0 4px;
    font-size: 1.45rem;
    color: var(--text);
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
    color: var(--text-2);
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
    border-radius: var(--radius-md);
    padding: 16px;
  }

  .posts-section h3 {
    margin: 0 0 14px;
    font-size: 1.05rem;
    color: var(--text);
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
    color: var(--text);
  }

  .post-privacy-badge {
    background: var(--card-bg-solid);
    border: 1px solid var(--border);
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 11px;
    color: var(--muted);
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
    color: var(--text-2);
    line-height: 1.5;
    font-size: 14px;
  }

  .show-more-btn {
    border: none;
    background: transparent;
    color: var(--primary);
    padding: 0;
    margin: -2px 0 12px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .show-more-btn:hover {
    color: var(--primary-strong);
  }

  .post-media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 10px;
    margin: 8px 0 10px;
  }

  .post-media-grid.single {
    grid-template-columns: minmax(200px, 420px);
  }

  .post-image {
    border-radius: 8px;
    overflow: hidden;
    border: 1px solid var(--border);
    background: var(--bg-deep);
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

  .post-image video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    background: #000;
  }

  .post-actions {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }

  .action-btn {
    padding: 6px 12px;
    background: transparent;
    border: 1px solid var(--border);
    border-radius: 20px;
    cursor: pointer;
    font-size: 12px;
    color: var(--text-2);
    transition: all 0.2s;
  }

  .action-btn:hover {
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--nav-hover-bg);
  }

  .comments-section {
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--border-subtle);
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
    color: var(--text);
  }

  .comment-text {
    font-size: 13px;
    color: var(--text-2);
  }

  .comment-input-row {
    display: flex;
    gap: 8px;
  }

  .comment-input {
    flex: 1;
    padding: 8px 12px;
    border: 1.5px solid var(--input-border);
    border-radius: 20px;
    font-size: 13px;
    outline: none;
    background: var(--input-bg);
    color: var(--text);
  }

  .comment-input:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-btn {
    padding: 8px 14px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
    border-radius: 20px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .comment-btn:hover {
    background: var(--nav-active-bg);
  }

  .comment-btn:disabled,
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
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    cursor: pointer;
    transition: background 0.2s;
  }

  .comment-attach:hover {
    background: var(--nav-active-bg);
  }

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
  }
  .uli-nick { font-size: 12px; color: var(--muted); font-weight: 400; }
</style>