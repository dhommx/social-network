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

  function handleFileChange(e) {
    imageFile = e.target.files[0];
  }

  async function loadPosts() {
    try {
      posts = await api("/posts");
    } catch (e) {
      console.error(e);
    }
  }

  async function loadComments(postId) {
    try {
      comments[postId] = await api(`/comments?post_id=${postId}`);
    } catch (e) {
      console.error(e);
    }
  }

  async function createPost() {
    if (!newPost.trim() && !imageFile) return;
    try {
      const form = new FormData();
      form.append("content", newPost);
      if (imageFile) form.append("image", imageFile);

      await api("/posts", { method: "POST", body: form });
      newPost = "";
      imageFile = null;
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

  onMount(loadPosts);
</script>

<h2>Feed</h2>

<div class="create-post">
  <textarea bind:value={newPost} placeholder="What's on your mind?" class="textarea"></textarea>
  <input type="file" accept="image/*,image/gif" on:change={handleFileChange} class="file-input" />
  <button on:click={createPost} class="btn primary">Post</button>
</div>

<div class="posts">
  {#each posts as post}
    <div class="post">
      <div class="post-header">
        <strong class="author">{post.author.name}</strong>
        <small class="timestamp">{post.createdAt}</small>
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
          Comments ({comments[post.id]?.length || 0})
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
</style>
