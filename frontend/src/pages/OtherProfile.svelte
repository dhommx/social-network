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
  .other-profile { width: 100%; max-width: 600px; margin: 0 auto; }
  .loading-state, .error-state { padding: 40px 20px; text-align: center; background: white; border-radius: 12px; border: 1px solid #e7ecf0; }
  .error-state h2 { margin: 0 0 10px 0; color: #f4212e; font-size: 1.3rem; }
  .error-state p { color: #536471; margin: 0 0 20px 0; }
  .btn-back { padding: 8px 16px; background: #1d9bf0; color: white; border: none; border-radius: 20px; cursor: pointer; font-weight: 600; font-size: 14px; }
  .btn-back:hover { background: #1a8cd8; }
  .profile-header { display: flex; justify-content: space-between; align-items: flex-start; gap: 20px; background: white; border: 1px solid #e7ecf0; border-radius: 12px; padding: 20px; margin-bottom: 20px; }
  .header-left { display: flex; gap: 16px; flex: 1; }
  .avatar { width: 80px; height: 80px; border-radius: 50%; overflow: hidden; flex-shrink: 0; background: linear-gradient(135deg, #1d9bf0, #764ba2); }
  .avatar img { width: 100%; height: 100%; object-fit: cover; }
  .avatar-fallback { width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; color: white; font-size: 2rem; font-weight: 700; }
  .profile-info { flex: 1; }
  .name { margin: 0 0 4px 0; font-size: 1.3rem; font-weight: 800; color: #0f1419; }
  .handle { margin: 0 0 8px 0; color: #536471; font-size: 14px; }
  .bio { margin: 0; color: #0f1419; font-size: 14px; line-height: 1.4; }
  .header-right { display: flex; gap: 8px; flex-direction: column; }
  .stats-row { display: flex; gap: 20px; margin-bottom: 20px; }
  .stat { display: flex; flex-direction: column; align-items: center; background: white; border: 1px solid #e7ecf0; border-radius: 12px; padding: 16px; flex: 1; }
  .stat strong { font-size: 1.4rem; color: #0f1419; }
  .stat span { font-size: 12px; color: #536471; margin-top: 4px; }
  .posts-section { background: white; border: 1px solid #e7ecf0; border-radius: 12px; padding: 16px; }
  .posts-section h3 { margin: 0 0 16px 0; font-size: 1.1rem; font-weight: 700; color: #0f1419; }
  .empty-posts { text-align: center; color: #536471; padding: 20px; margin: 0; }
  .private-profile-msg { text-align: center; padding: 40px 20px; }
  .lock-icon { font-size: 3rem; margin: 0 0 12px 0; }
  .msg-title { font-size: 1.1rem; font-weight: 700; color: #0f1419; margin: 0 0 8px 0; }
  .msg-subtitle { font-size: 14px; color: #536471; margin: 0; }
  .posts-list { display: flex; flex-direction: column; gap: 16px; }
  .post-card { border: 1px solid #e7ecf0; border-radius: 12px; padding: 16px; background: #f7f9fa; }
  .post-header { display: flex; gap: 8px; align-items: center; margin-bottom: 12px; font-size: 13px; }
  .post-author { font-weight: 700; color: #0f1419; }
  .post-privacy-badge { background: #e7ecf0; padding: 2px 8px; border-radius: 12px; font-size: 12px; color: #536471; }
  .post-date { color: #536471; font-size: 12px; margin-left: auto; }
  .post-content { margin: 0 0 12px 0; color: #0f1419; line-height: 1.4; }
  .post-image { margin: 12px 0; border-radius: 8px; overflow: hidden; }
  .post-image img { width: 100%; max-height: 400px; object-fit: cover; }
  .post-actions { display: flex; gap: 8px; margin-top: 12px; }
  .action-btn { padding: 6px 12px; background: none; border: 1px solid #e7ecf0; border-radius: 20px; cursor: pointer; font-size: 13px; color: #536471; transition: background 0.15s; }
  .action-btn:hover { background: #f7f9fa; }
  .comments-section { margin-top: 12px; padding-top: 12px; border-top: 1px solid #e7ecf0; }
  .comments-list { margin-bottom: 12px; }
  .comment { display: flex; flex-direction: column; gap: 4px; margin-bottom: 8px; padding: 8px; background: white; border-radius: 8px; }
  .comment-author { font-weight: 600; font-size: 13px; color: #0f1419; }
  .comment-text { font-size: 13px; color: #536471; }
  .comment-input-row { display: flex; gap: 8px; }
  .comment-input { flex: 1; padding: 8px 12px; border: 1px solid #e7ecf0; border-radius: 20px; font-size: 13px; outline: none; }
  .comment-input:focus { border-color: #1d9bf0; }
  .comment-btn { padding: 8px 16px; background: #1d9bf0; color: white; border: none; border-radius: 20px; cursor: pointer; font-weight: 600; font-size: 13px; }
  .comment-btn:hover { background: #1a8cd8; }
</style>