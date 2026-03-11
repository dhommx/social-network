<script>
  import { api } from "../api";
  import { onMount } from "svelte";
  import { createEventDispatcher } from 'svelte';

  const dispatch = createEventDispatcher();

  let posts = [];
  let newPost = "";
  let imageFile;
  let comments = {};
  let showComments = {};
  let newComment = {};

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
    if (!newPost.trim() && !imageFile) return;
    if (privacy === "private" && selectedViewers.length === 0) {
      alert("Please select at least one follower who can see this post.");
      return;
    }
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
      loadPosts();
    } catch (e) {
      alert(e.message);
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
      await api("/comments", { method: "POST", body: JSON.stringify({ post_id: postId, content: newComment[postId] }) });
      newComment[postId] = "";
      loadComments(postId);
    } catch (e) {
      alert(e.message);
    }
  }

  function toProfile() {
    dispatch('toProfile');
  }

  function privacyLabel(p) {
    if (p === "almost_private") return "🔒 Followers";
    if (p === "private") return "🔐 Selected";
    return "🌍 Public";
  }

  onMount(loadPosts);
</script>

<h2>Feed</h2>

<div class="create-post">
  <textarea bind:value={newPost} placeholder="What's on your mind?" class="textarea"></textarea>

  <div class="privacy-selector">
    <label class="privacy-label">Post privacy:</label>
    <div class="privacy-options">
      <button class="privacy-btn" class:active={privacy === "public"} on:click={() => { privacy = "public"; onPrivacyChange(); }}>
        🌍 Public
      </button>
      <button class="privacy-btn" class:active={privacy === "almost_private"} on:click={() => { privacy = "almost_private"; onPrivacyChange(); }}>
        🔒 Followers
      </button>
      <button class="privacy-btn" class:active={privacy === "private"} on:click={() => { privacy = "private"; onPrivacyChange(); }}>
        🔐 Selected
      </button>
    </div>
  </div>

  {#if showViewerPicker}
    <div class="viewer-picker">
      <p class="picker-title">Select followers who can see this post:</p>
      {#if followers.length === 0}
        <p class="no-followers">You have no followers yet.</p>
      {:else}
        <div class="viewer-list">
          {#each followers as f}
            <button
              class="viewer-chip"
              class:selected={selectedViewers.includes(f.id)}
              on:click={() => toggleViewer(f.id)}
            >
              {f.nickname || (f.firstName + " " + f.lastName)}
              {#if selectedViewers.includes(f.id)}✓{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  <input type="file" accept="image/*,image/gif" on:change={handleFileChange} class="file-input" />
  <button on:click={createPost} class="btn primary">Post</button>
</div>

<div class="posts">
  {#each posts as post}
    <div class="post">
      <div class="post-header">
        <strong class="author">{post.author.name}</strong>
        <div class="post-meta">
          <span class="privacy-badge">{privacyLabel(post.privacy)}</span>
          <small class="timestamp">{post.createdAt}</small>
        </div>
      </div>
      {#if post.content}
        <p class="content">{post.content}</p>
      {/if}
      {#if post.image}
        <div class="post-image">
          <img src={"http://localhost:8080/" + post.image} alt="Post image" />
        </div>
      {/if}
      <div class="comments-section">
        <button on:click={() => toggleComments(post.id)} class="btn secondary small">
          Comments 
        </button>
        {#if showComments[post.id]}
          <div class="comments-list">
            {#each comments[post.id] || [] as comment}
              <div class="comment">
                <strong class="comment-author">{comment.author}</strong>
                <span class="comment-content">{comment.content}</span>
                <small class="comment-time">{comment.createdAt}</small>
              </div>
            {/each}
          </div>
          <div class="add-comment">
            <input bind:value={newComment[post.id]} placeholder="Add a comment..." class="comment-input" />
            <button on:click={() => addComment(post.id)} class="btn primary small">Comment</button>
          </div>
        {/if}
      </div>
    </div>
  {/each}
</div>

<div class="nav">
  <button on:click={toProfile} class="btn secondary">Profile</button>
</div>

<style>
  h2 {
    margin-bottom: 30px;
    color: #333;
    font-size: 1.8rem;
  }

  .create-post {
    margin-bottom: 30px;
    display: flex;
    flex-direction: column;
    gap: 15px;
  }

  .textarea {
    padding: 15px;
    border: 2px solid #e1e5e9;
    border-radius: 12px;
    font-size: 16px;
    resize: vertical;
    min-height: 100px;
    font-family: inherit;
    transition: border-color 0.3s ease;
  }

  .textarea:focus {
    outline: none;
    border-color: #667eea;
  }

  .file-input {
    padding: 8px;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    font-size: 14px;
    margin-bottom: 10px;
  }

  .file-input:focus {
    outline: none;
    border-color: #667eea;
  }

  .btn {
    align-self: flex-end;
    padding: 12px 24px;
    border: none;
    border-radius: 8px;
    font-size: 16px;
    cursor: pointer;
    transition: all 0.3s ease;
  }

  .primary {
    background: #667eea;
    color: white;
  }

  .primary:hover {
    background: #5a6fd8;
    transform: translateY(-1px);
  }

  .secondary {
    background: #6c757d;
    color: white;
  }

  .secondary:hover {
    background: #5a6268;
  }

  .posts {
    margin-bottom: 30px;
  }

  .post {
    background: white;
    border: 1px solid #e1e5e9;
    border-radius: 12px;
    margin-bottom: 20px;
    padding: 20px;
    box-shadow: 0 2px 8px rgba(0,0,0,0.05);
    transition: box-shadow 0.3s ease;
  }

  .post:hover {
    box-shadow: 0 4px 16px rgba(0,0,0,0.1);
  }

  .post-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }

  .post-meta {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .privacy-badge {
    font-size: 0.75rem;
    padding: 2px 8px;
    border-radius: 12px;
    background: #f0f0f0;
    color: #555;
  }

  .author {
    color: #667eea;
    font-size: 1.1rem;
  }

  .timestamp {
    color: #6c757d;
    font-size: 0.9rem;
  }

  .content {
    line-height: 1.6;
    margin: 0 0 15px 0;
  }

  .post-image {
    margin-top: 15px;
  }

  .post-image img {
    max-width: 100%;
    height: auto;
    border-radius: 8px;
    display: block;
  }

  .comments-section {
    margin-top: 15px;
  }

  .comments-list {
    margin: 10px 0;
  }

  .comment {
    background: #f8f9fa;
    padding: 10px;
    border-radius: 6px;
    margin-bottom: 8px;
  }

  .comment-author {
    color: #667eea;
    margin-right: 8px;
  }

  .comment-content {
    margin-left: 8px;
  }

  .comment-time {
    color: #6c757d;
    font-size: 0.8rem;
    margin-left: 10px;
  }

  .add-comment {
    display: flex;
    gap: 10px;
    margin-top: 10px;
  }

  .comment-input {
    flex: 1;
    padding: 8px 12px;
    border: 1px solid #e1e5e9;
    border-radius: 6px;
    font-size: 14px;
  }

  .comment-input:focus {
    outline: none;
    border-color: #667eea;
  }

  .small {
    padding: 6px 12px;
    font-size: 14px;
  }

  .nav {
    text-align: center;
  }

  /* Privacy Selector */
  .privacy-selector {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .privacy-label {
    font-size: 0.9rem;
    color: #555;
    font-weight: 600;
  }

  .privacy-options {
    display: flex;
    gap: 8px;
  }

  .privacy-btn {
    padding: 8px 16px;
    border: 2px solid #e1e5e9;
    border-radius: 20px;
    background: white;
    cursor: pointer;
    font-size: 0.85rem;
    transition: all 0.2s ease;
  }

  .privacy-btn:hover {
    border-color: #667eea;
  }

  .privacy-btn.active {
    background: #667eea;
    color: white;
    border-color: #667eea;
  }

  /* Viewer Picker */
  .viewer-picker {
    background: #f8f9fa;
    border: 1px solid #e1e5e9;
    border-radius: 10px;
    padding: 15px;
  }

  .picker-title {
    font-size: 0.9rem;
    color: #333;
    margin: 0 0 10px 0;
    font-weight: 600;
  }

  .no-followers {
    color: #999;
    font-size: 0.85rem;
    margin: 0;
  }

  .viewer-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .viewer-chip {
    padding: 6px 14px;
    border: 2px solid #e1e5e9;
    border-radius: 20px;
    background: white;
    cursor: pointer;
    font-size: 0.85rem;
    transition: all 0.2s ease;
  }

  .viewer-chip:hover {
    border-color: #667eea;
  }

  .viewer-chip.selected {
    background: #667eea;
    color: white;
    border-color: #667eea;
  }
</style>
