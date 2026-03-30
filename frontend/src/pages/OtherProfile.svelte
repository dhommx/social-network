<script>
  import { createEventDispatcher } from 'svelte';
  import { api } from "../api";
  import { onMount } from "svelte";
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
  let postsError = "";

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

  onMount(loadProfile);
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
      <div class="stat">
        <strong>{stats.followers}</strong>
        <span>Followers</span>
      </div>
      <div class="stat">
        <strong>{stats.following}</strong>
        <span>Following</span>
      </div>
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
                  <img src={"http://localhost:8080/" + post.image} alt="Post" />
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
    background: linear-gradient(180deg, rgba(15, 23, 36, 0.96), rgba(10, 16, 27, 0.95));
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
    border: 1px solid rgba(32, 227, 210, 0.36);
    background: rgba(32, 227, 210, 0.09);
    color: var(--primary);
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .btn-back:hover {
    background: rgba(32, 227, 210, 0.16);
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
    border: 2px solid rgba(32, 227, 210, 0.35);
    background: rgba(32, 227, 210, 0.12);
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
    color: #b9fff8;
    font-size: 2rem;
    font-weight: 700;
  }

  .profile-info {
    flex: 1;
  }

  .name {
    margin: 0 0 4px;
    font-size: 1.45rem;
    color: #e8f4ff;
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
    color: #d4e7f7;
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
    color: #e8f4ff;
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
    color: #e8f4ff;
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
    color: #e8f4ff;
  }

  .post-privacy-badge {
    background: #0d1826;
    border: 1px solid #274157;
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 11px;
    color: #8ea7c0;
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
    color: #d4e7f7;
    line-height: 1.5;
    font-size: 14px;
  }

  .post-image {
    margin: 12px 0;
    border-radius: 8px;
    overflow: hidden;
    border: 1px solid #223d53;
    background: #08111c;
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .post-image img {
    width: 100%;
    height: 100%;
    object-fit: contain;
  }

  .post-actions {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }

  .action-btn {
    padding: 6px 12px;
    background: transparent;
    border: 1px solid #274157;
    border-radius: 20px;
    cursor: pointer;
    font-size: 12px;
    color: #9bb5cd;
    transition: all 0.2s;
  }

  .action-btn:hover {
    border-color: rgba(32, 227, 210, 0.36);
    color: var(--primary);
    background: rgba(32, 227, 210, 0.08);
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
    color: #e8f4ff;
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
    border: 1.5px solid #1f3750;
    border-radius: 20px;
    font-size: 13px;
    outline: none;
    background: #0a121d;
    color: #dff1ff;
  }

  .comment-input:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-btn {
    padding: 8px 14px;
    background: rgba(32, 227, 210, 0.16);
    color: #bafffa;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    font-weight: 700;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .comment-btn:hover {
    background: rgba(32, 227, 210, 0.24);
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
</style>