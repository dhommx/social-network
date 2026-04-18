<script>
  import { createEventDispatcher } from 'svelte';
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import ImageLightbox from "../components/ImageLightbox.svelte";

  const dispatch = createEventDispatcher();

  let user = null;
  let myPosts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let commentImage = {};
  let commentSubmitting = {};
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
    background: #0F141B;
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

  .profile-stats-row {
    display: flex;
    gap: 12px;
    margin-bottom: 12px;
    align-items: stretch;
  }

  .stat-card {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: 4px;
    min-height: 92px;
    border-radius: 12px;
    flex: 1;
    padding: 14px;
  }

  .stat-card strong {
    font-size: 1.1rem;
    color: #e4f4ff;
  }

  .stat-card span {
    font-size: 11px;
    color: #88a3bc;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .profile-bio,
  .comment-text {
    color: #d0e5f7;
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
    display: flex;
    gap: 12px;
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-md);
    padding: 18px;
    margin-bottom: 14px;
    transition: border-color 0.2s, transform 0.2s;
    box-shadow: var(--card-shadow);
    width: 100%;
    overflow: hidden;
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

  .post-avatar img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    display: block;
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
    margin: 0 0 10px 0;
    font-size: 14px;
    line-height: 1.7;
    color: #d6e8f7;
    word-wrap: break-word;
  }

  .post-time {
    font-size: 12px;
    color: var(--muted);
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

  .show-more-btn:hover {
    color: var(--primary-strong);
  }

  .post-media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 10px;
    margin-bottom: 10px;
  }

  .post-media-grid.single {
    grid-template-columns: minmax(200px, 420px);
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

  .post-actions {
    display: flex;
    gap: 4px;
    margin-bottom: 4px;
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
    align-items: flex-start;
    padding: 6px 0;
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
    .profile-stats-row,
    .profile-info {
      justify-content: center;
    }

    .profile-stats-row {
      flex-direction: column;
    }

  }

  .stat-btn {
    border: 1px solid rgba(120, 160, 255, 0.1);
    cursor: pointer;
    color: inherit;
    font: inherit;
    transition: transform 0.15s, border-color 0.15s;
  }

  .stat-btn:hover {
    transform: translateY(-1px);
    border-color: rgba(59, 130, 246, 0.36);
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
