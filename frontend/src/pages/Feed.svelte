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

  function privacyLabel(p) {
    if (p === "almost_private") return "🔒 Followers";
    if (p === "private") return "🔐 Selected";
    return "🌍 Public";
  }

  onMount(loadPosts);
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
      <button on:click={createPost} class="post-btn">Post</button>
    </div>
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
            <img src={"http://localhost:8080/" + post.image} alt="Post" />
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
                <span class="comment-text">{comment.content}</span>
                <span class="comment-time">{comment.createdAt}</span>
              </div>
            {/each}

            <div class="comment-input-row">
              <input
                bind:value={newComment[post.id]}
                placeholder="Add a comment..."
                class="comment-input"
                on:keydown={(e) => e.key === 'Enter' && addComment(post.id)}
              />
              <button on:click={() => addComment(post.id)} class="comment-send">Reply</button>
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

<style>
  /* ---- Composer ---- */
  .composer {
    display: flex;
    gap: 12px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 16px;
  }

  .composer-avatar {
    flex-shrink: 0;
  }

  .avatar-circle {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    background: #e8f5fd;
    color: #1d9bf0;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.1rem;
    font-weight: 700;
  }

  .composer-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .composer-textarea {
    width: 100%;
    padding: 10px 0;
    border: none;
    border-bottom: 1px solid #e7ecf0;
    border-radius: 0;
    font-size: 17px;
    font-family: inherit;
    color: #0f1419;
    background: transparent;
    resize: none;
    outline: none;
    box-shadow: none;
    box-sizing: border-box;
    margin: 0;
    transition: none;
  }

  .composer-textarea:focus {
    border-bottom-color: #1d9bf0;
    box-shadow: none;
    background: transparent;
  }

  .composer-textarea::placeholder {
    color: #aab8c2;
    font-size: 17px;
  }

  .composer-privacy {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;
  }

  .priv-btn {
    padding: 5px 14px;
    border: 1.5px solid #e7ecf0;
    border-radius: 999px;
    background: white;
    color: #536471;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.15s;
    width: auto;
  }

  .priv-btn:hover {
    border-color: #1d9bf0;
    color: #1d9bf0;
    transform: none;
    background: white;
  }

  .priv-btn.active {
    background: #1d9bf0;
    border-color: #1d9bf0;
    color: white;
  }

  .viewer-picker {
    background: #f7f9fa;
    border: 1px solid #e7ecf0;
    border-radius: 10px;
    padding: 12px;
  }

  .picker-label {
    font-size: 13px;
    font-weight: 600;
    color: #0f1419;
    margin: 0 0 8px 0;
  }

  .picker-empty {
    font-size: 13px;
    color: #536471;
    margin: 0;
  }

  .viewer-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .viewer-chip {
    padding: 5px 12px;
    border: 1.5px solid #e7ecf0;
    border-radius: 999px;
    background: white;
    color: #536471;
    font-size: 13px;
    cursor: pointer;
    transition: all 0.15s;
    width: auto;
  }

  .viewer-chip.selected {
    background: #1d9bf0;
    border-color: #1d9bf0;
    color: white;
  }

  .composer-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid #e7ecf0;
    padding-top: 10px;
  }

  .attach-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    color: #1d9bf0;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    padding: 6px 12px;
    border-radius: 999px;
    transition: background 0.15s;
    max-width: 160px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .attach-btn:hover {
    background: #e8f5fd;
  }

  .post-btn {
    padding: 8px 22px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
  }

  .post-btn:hover {
    background: #1a8cd8;
    transform: none;
  }

  /* ---- Feed ---- */
  .feed {
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .post {
    display: flex;
    gap: 12px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 12px;
    transition: box-shadow 0.15s;
  }

  .post:hover {
    box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  }

  .post-left {
    flex-shrink: 0;
  }

  .post-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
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
    color: #0f1419;
    font-size: 15px;
  }

  .post-badge {
    font-size: 12px;
    padding: 2px 8px;
    background: #f7f9fa;
    border: 1px solid #e7ecf0;
    border-radius: 999px;
    color: #536471;
  }

  .post-time {
    font-size: 13px;
    color: #536471;
    margin-left: auto;
  }

  .post-text {
    margin: 0 0 10px 0;
    font-size: 15px;
    line-height: 1.6;
    color: #0f1419;
    word-wrap: break-word;
  }

  .post-img-wrap {
    margin-bottom: 10px;
    border-radius: 12px;
    overflow: hidden;
    border: 1px solid #e7ecf0;
  }

  .post-img-wrap img {
    width: 100%;
    height: auto;
    display: block;
  }

  /* ---- Post Actions ---- */
  .post-actions {
    display: flex;
    gap: 4px;
    margin-bottom: 4px;
  }

  .action-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    background: none;
    border: none;
    border-radius: 999px;
    color: #536471;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.15s;
    width: auto;
  }

  .action-btn:hover {
    background: #e8f5fd;
    color: #1d9bf0;
    transform: none;
  }

  /* ---- Comments ---- */
  .comments {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid #e7ecf0;
  }

  .comment {
    display: flex;
    gap: 6px;
    align-items: baseline;
    padding: 6px 0;
    font-size: 14px;
    flex-wrap: wrap;
  }

  .comment-author {
    font-weight: 700;
    color: #0f1419;
  }

  .comment-text {
    color: #0f1419;
    flex: 1;
    word-wrap: break-word;
  }

  .comment-time {
    font-size: 12px;
    color: #536471;
    white-space: nowrap;
  }

  .comment-input-row {
    display: flex;
    gap: 8px;
    margin-top: 10px;
  }

  .comment-input {
    flex: 1;
    padding: 9px 14px;
    border: 1.5px solid #e7ecf0;
    border-radius: 999px;
    font-size: 14px;
    font-family: inherit;
    background: #f7f9fa;
    color: #0f1419;
    transition: all 0.2s;
    box-sizing: border-box;
    margin: 0;
  }

  .comment-input:focus {
    outline: none;
    border-color: #1d9bf0;
    background: white;
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
  }

  .comment-send {
    padding: 8px 18px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
    white-space: nowrap;
  }

  .comment-send:hover {
    background: #1a8cd8;
    transform: none;
  }

  /* ---- Empty ---- */
  .empty-feed {
    text-align: center;
    padding: 60px 20px;
    color: #536471;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
  }

  .empty-feed p {
    margin: 0;
    font-size: 16px;
    color: #536471;
  }
</style>
