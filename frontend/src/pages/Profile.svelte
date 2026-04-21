<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import ImageLightbox from "../components/ImageLightbox.svelte";
  import VideoPlayer from "../components/VideoPlayer.svelte";

  const dispatch = createEventDispatcher();

  let user = null;
  let myPosts = [];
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
  let lightbox;
  const POST_PREVIEW_LIMIT = 150;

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
      const data = await api("/myposts");
      myPosts = Array.isArray(data) ? data.map(post => ({ ...post, _expanded: false })) : [];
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

  function toFeed() {
    dispatch('toFeed');
  }

  function editProfile() {
    dispatch('toEditProfile');
  }

  function toggleComments(postId) {
    showComments[postId] = !showComments[postId];
    if (showComments[postId]) {
      loadComments(postId);
    }
  }

  async function toggleLike(postIndex, type) {
    if (postIndex < 0 || postIndex >= myPosts.length) return;

    const post = myPosts[postIndex];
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
      myPosts[postIndex] = myPosts[postIndex];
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

  function isLongPost(content) {
    return typeof content === "string" && content.length > POST_PREVIEW_LIMIT;
  }

  function displayedPostContent(post) {
    const content = post?.content || "";
    if (!isLongPost(content) || post?._expanded) return content;
    return content.slice(0, POST_PREVIEW_LIMIT).trimEnd() + "...";
  }

  function togglePostExpanded(index) {
    myPosts = myPosts.map((post, i) =>
      i === index ? { ...post, _expanded: !post._expanded } : post
    );
  }

  function getPostMedia(post) {
    const media = Array.isArray(post?.media) ? post.media : [];
    if (media.length > 0) return media;
    if (post?.image) return [{ url: post.image, type: "image" }];
    return [];
  }

  async function deletePost(postId) {
    if (!confirm("Delete this post? This cannot be undone.")) return;
    try {
      await api(`/posts?id=${postId}`, { method: "DELETE" });
      myPosts = myPosts.filter(p => p.id !== postId);
    } catch (e) {
      alert(e.message || "Could not delete post.");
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
      const postIndex = myPosts.findIndex(p => p.id === postId);
      if (postIndex !== -1) {
        myPosts[postIndex].commentCount++;
      }
      
      await loadComments(postId);
    } catch (e) {
      alert(e.message || "Could not add your comment.");
    } finally {
      commentSubmitting[postId] = false;
    }
  }

  onMount(() => {
    load();
  });
</script>

{#if user}
  <div class="profile-header profile-card">
    <div class="avatar-wrap">
      {#if user.avatar}
        <img src={fileUrl(user.avatar)} alt="Avatar" class="avatar" />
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

      {#if user.about}
        <p class="profile-bio">{user.about}</p>
      {/if}
    </div>
  </div>

  <div class="profile-stats-row">
    <div class="stat-card profile-card">
      <strong>{myPosts.length}</strong>
      <span>Posts</span>
    </div>
    <button class="stat-card stat-btn profile-card" on:click={openFollowersList}>
      <strong>{stats.followers}</strong>
      <span>Followers</span>
    </button>
    <button class="stat-card stat-btn profile-card" on:click={openFollowingList}>
      <strong>{stats.following}</strong>
      <span>Following</span>
    </button>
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
        {#each myPosts as post, index}
          <div class="post">
            <div class="post-left">
              <div class="post-avatar">
                {#if user.avatar}
                  <img src={fileUrl(user.avatar)} alt="Avatar" />
                {:else}
                  {user.firstName.charAt(0).toUpperCase()}
                {/if}
              </div>
            </div>

            <div class="post-right">
              <div class="post-header">
                <span class="post-author">{user.firstName} {user.lastName}</span>
                <span class="post-badge">
                  {#if post.privacy === "almost_private"}🔒 Followers
                  {:else if post.privacy === "private"}🔐 Selected
                  {:else}🌍 Public{/if}
                </span>
                <small class="post-time">{post.createdAt}</small>
                <button class="btn-delete-post" on:click={() => deletePost(post.id)} title="Delete post" aria-label="Delete post">
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
                    <path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"/>
                  </svg>
                </button>
              </div>

              {#if post.content}
                <p class="post-text break-words whitespace-pre-wrap">{displayedPostContent(post)}</p>
                {#if isLongPost(post.content)}
                  <button type="button" class="show-more-btn" on:click={() => togglePostExpanded(index)}>
                    {post._expanded ? "Show less" : "Show all"}
                  </button>
                {/if}
              {/if}

              {#if getPostMedia(post).length > 0}
                <div class="post-media-grid" class:single={getPostMedia(post).length === 1}>
                  {#each getPostMedia(post) as media}
                    <div class="post-img-wrap">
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
                          <img src={fileUrl(media.url)} alt="User post" />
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
                <div class="comments">
                  {#each comments[post.id] || [] as comment}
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
                      <span class="comment-time">{comment.createdAt}</span>
                    </div>
                  {/each}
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
      {/if}
    </div>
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
  .profile-card,
  .follow-requests-panel,
  .empty-posts {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    box-shadow: var(--card-shadow);
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .profile-header {
    display: flex;
    gap: 24px;
    align-items: flex-start;
    border-radius: var(--radius-lg);
    padding: 26px;
    margin-bottom: 10px;
  }

  .avatar {
    width: 88px;
    height: 88px;
    border-radius: 50%;
    object-fit: cover;
    border: 2.5px solid var(--primary-border);
    display: block;
  }

  .avatar-placeholder {
    width: 88px;
    height: 88px;
    border-radius: 50%;
    border: 2.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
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
    font-size: 1.45rem;
    color: var(--text);
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .btn-edit {
    padding: 7px 16px;
    border: 1.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    width: auto;
    transition: background 0.2s, box-shadow 0.2s;
  }

  .btn-edit:hover {
    background: var(--nav-active-bg);
    box-shadow: 0 4px 12px var(--primary-glow);
  }

  .profile-handle {
    color: var(--muted);
    font-size: 13px;
    margin: 2px 0 0;
  }

  .profile-bio {
    color: var(--text-2);
    font-size: 14px;
    line-height: 1.6;
    margin: 6px 0 0;
  }

  .profile-stats-row {
    display: flex;
    gap: 10px;
    margin-bottom: 10px;
    align-items: stretch;
  }

  .stat-card {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: 4px;
    min-height: 86px;
    border-radius: var(--radius-sm);
    flex: 1;
    padding: 14px;
  }

  .stat-card strong {
    font-size: 1.3rem;
    font-weight: 800;
    color: var(--text);
  }

  .stat-card span {
    font-size: 10px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 600;
  }

  .section-title {
    font-size: 11px;
    color: var(--muted);
    margin: 0 0 12px;
    padding-left: 2px;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 700;
  }

  .post {
    display: flex;
    gap: 14px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 18px;
    margin-bottom: 10px;
    transition: border-color 0.2s, box-shadow 0.2s, transform 0.2s;
    box-shadow: var(--card-shadow);
    width: 100%;
    overflow: hidden;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .post:hover {
    border-color: var(--card-hover-border);
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.06);
    transform: translateY(-2px);
  }

  .post-left { flex-shrink: 0; }

  .post-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    border: 1.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.9rem;
    font-weight: 700;
    overflow: hidden;
  }

  .post-avatar img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    display: block;
  }

  .post-right { flex: 1; min-width: 0; }

  .post-header {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 7px;
  }

  .post-author {
    font-weight: 700;
    color: var(--text);
    font-size: 14px;
  }

  .post-badge {
    font-size: 10px;
    padding: 3px 9px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--muted);
    letter-spacing: 0.06em;
    text-transform: uppercase;
    font-weight: 600;
  }

  .post-text {
    margin: 0 0 10px;
    font-size: 14px;
    line-height: 1.7;
    color: var(--text-2);
    word-wrap: break-word;
  }

  .post-time {
    font-size: 11px;
    color: var(--muted-2);
    margin-left: auto;
  }

  .break-words {
    overflow-wrap: anywhere;
    word-break: break-word;
  }

  .show-more-btn {
    border: none;
    background: transparent;
    color: var(--primary);
    padding: 0;
    margin: -2px 0 10px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .show-more-btn:hover { color: var(--primary-strong); }

  .post-media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 8px;
    margin-bottom: 10px;
  }

  .post-media-grid.single { grid-template-columns: minmax(200px, 420px); }

  .post-img-wrap {
    margin-bottom: 6px;
    border-radius: 12px;
    overflow: hidden;
    border: 1px solid var(--border);
    background: var(--bg-elevated);
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: var(--shadow-md);
  }

  .btn-delete-post {
    margin-left: auto;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
    flex-shrink: 0;
  }

  .btn-delete-post:hover {
    background: var(--danger-subtle);
    color: var(--danger);
  }

  .post-actions {
    display: flex;
    gap: 4px;
    margin: 4px 0;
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
    transition: transform 0.3s;
  }

  .post-img-wrap img:hover { transform: scale(1.02); }

  .post-img-wrap video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    background: #000;
  }

  .action-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    width: auto;
    transition: all 0.2s;
  }

  .action-btn:hover {
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
  }

  .comments {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--border-subtle);
  }

  .comment {
    display: flex;
    gap: 6px;
    align-items: flex-start;
    padding: 5px 0;
    font-size: 13px;
    flex-wrap: wrap;
  }

  .comment-author { font-weight: 700; color: var(--text); }
  .comment-text   { color: var(--text-2); flex: 1; word-wrap: break-word; }
  .comment-time   { font-size: 11px; color: var(--muted-2); white-space: nowrap; }

  .comment-input-row {
    display: flex;
    gap: 8px;
    margin-top: 10px;
    align-items: center;
  }

  .comment-input {
    flex: 1;
    padding: 9px 14px;
    border: 1.5px solid var(--input-border);
    border-radius: 999px;
    font-size: 13px;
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

  .comment-send {
    padding: 8px 16px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
    transition: background 0.2s, box-shadow 0.2s;
  }

  .comment-send:hover {
    background: var(--nav-active-bg);
    box-shadow: 0 4px 12px var(--primary-glow);
  }

  .comment-send:disabled,
  .comment-input:disabled { opacity: 0.55; cursor: not-allowed; }

  .comment-attach {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    flex-shrink: 0;
    border-radius: 10px;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    cursor: pointer;
    transition: background 0.2s;
  }

  .comment-attach:hover { background: var(--nav-active-bg); }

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
    border-radius: 10px;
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
    border-radius: 10px;
    border: 1px solid var(--primary-border);
    margin: 4px 0;
    display: block;
  }

  .empty-posts {
    text-align: center;
    padding: 44px 20px;
    border-radius: var(--radius-md);
    color: var(--muted);
  }

  .empty-posts p { margin: 0; font-size: 14px; }

  .follow-requests-panel {
    border-radius: var(--radius-sm);
    margin-bottom: 10px;
    padding: 14px;
  }

  .follow-requests-panel h3 {
    margin: 0 0 10px;
    font-size: 11px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    font-weight: 700;
  }

  .follow-requests-list {
    list-style: none;
    padding: 0;
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .follow-request-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 9px 12px;
    color: var(--text-2);
    font-size: 13px;
    background: var(--surface);
  }

  .request-actions button { margin-left: 6px; }

  .btn-accept,
  .btn-reject {
    padding: 5px 12px;
    border-radius: 999px;
    border: none;
    cursor: pointer;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    transition: opacity 0.15s;
  }

  .btn-accept {
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
  }

  .btn-accept:hover { background: var(--nav-active-bg); }

  .btn-reject {
    background: var(--danger-subtle);
    color: var(--danger);
    border: 1px solid rgba(244, 63, 94, 0.25);
  }

  .btn-reject:hover { filter: brightness(1.1); }

  .not-logged { text-align: center; color: var(--muted); }

  @media (max-width: 600px) {
    .profile-header {
      flex-direction: column;
      align-items: center;
      text-align: center;
    }

    .profile-top-row,
    .profile-stats-row,
    .profile-info { justify-content: center; }

    .profile-stats-row { flex-direction: column; }
  }

  .stat-btn {
    border: 1px solid var(--card-border);
    cursor: pointer;
    color: inherit;
    font: inherit;
    transition: transform 0.15s, border-color 0.15s, box-shadow 0.15s;
  }

  .stat-btn:hover {
    transform: translateY(-1px);
    border-color: var(--primary-border);
    box-shadow: 0 4px 12px var(--primary-glow);
  }

  .user-list-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
    backdrop-filter: blur(4px);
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
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-xl);
    overflow: hidden;
    animation: rise-in 200ms ease-out;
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
    border-radius: 6px;
    transition: background 0.15s, color 0.15s;
  }

  .user-list-close:hover { color: var(--text); background: var(--surface-2); }

  .user-list-body {
    max-height: 380px;
    overflow-y: auto;
    padding: 6px 0;
  }

  .user-list-empty {
    text-align: center;
    color: var(--muted);
    padding: 28px;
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
    transition: background 0.14s;
  }

  .user-list-item:hover { background: var(--nav-hover-bg); }

  .uli-avatar {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: var(--primary-subtle);
    color: var(--primary);
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    flex-shrink: 0;
    overflow: hidden;
    border: 1px solid var(--primary-border);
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
