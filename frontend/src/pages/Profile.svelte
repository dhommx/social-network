<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount } from "svelte";
  import EditProfile from "./EditProfile.svelte";

  const dispatch = createEventDispatcher();

  let user = null;
  let myPosts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let showEditor = false;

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

  onMount(load);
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
          <div class="stat">
            <strong>{stats.followers}</strong>
            <span>Followers</span>
          </div>
          <div class="stat">
            <strong>{stats.following}</strong>
            <span>Following</span>
          </div>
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
                <img src={"http://localhost:8080/" + post.image} alt="User post" />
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

<style>
  .profile-header,
  .privacy-bar,
  .post,
  .follow-requests-panel,
  .empty-posts {
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
    border: 1px solid var(--border);
    box-shadow: var(--shadow-lg);
  }

  .profile-header {
    display: flex;
    gap: 24px;
    align-items: flex-start;
    border-radius: var(--radius-md);
    padding: 22px;
    margin-bottom: 12px;
  }

  .avatar {
    width: 90px;
    height: 90px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid rgba(32, 227, 210, 0.35);
    display: block;
  }

  .avatar-placeholder {
    width: 90px;
    height: 90px;
    border-radius: 50%;
    border: 2px solid rgba(32, 227, 210, 0.35);
    background: rgba(32, 227, 210, 0.12);
    color: #b9fff8;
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
    color: #ecf6ff;
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .btn-edit {
    padding: 7px 14px;
    border: 1px solid rgba(32, 227, 210, 0.36);
    background: rgba(32, 227, 210, 0.08);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    width: auto;
  }

  .btn-edit:hover {
    background: rgba(32, 227, 210, 0.16);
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
    border-radius: 12px;
    padding: 12px 16px;
    margin-bottom: 12px;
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
    color: #8ea7c0;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .toggle-option.active {
    background: rgba(32, 227, 210, 0.14);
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
    padding: 16px;
    margin-bottom: 12px;
  }

  .post-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
  }

  .post-badge {
    font-size: 11px;
    padding: 3px 10px;
    background: #0d1826;
    border: 1px solid #274157;
    border-radius: 999px;
    color: #8ea7c0;
    letter-spacing: 0.05em;
    text-transform: uppercase;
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
    border: 1px solid #223d53;
    background: #08111c;
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .post-img-wrap img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    display: block;
  }

  .action-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 10px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: #8ea7c0;
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    width: auto;
  }

  .action-btn:hover {
    border-color: rgba(32, 227, 210, 0.32);
    color: var(--primary);
    background: rgba(32, 227, 210, 0.08);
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
    border: 1.5px solid #1f3750;
    border-radius: 999px;
    font-size: 13px;
    background: #0a121d;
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
    background: rgba(32, 227, 210, 0.16);
    color: #bafffa;
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
  }

  .comment-send:hover {
    background: rgba(32, 227, 210, 0.24);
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
    border: 1px solid #1f3750;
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
    background: rgba(32, 227, 210, 0.18);
    color: #bafffa;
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
</style>
