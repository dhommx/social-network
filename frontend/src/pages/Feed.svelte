<script>
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import { createEventDispatcher } from 'svelte';
  import ImageLightbox from "../components/ImageLightbox.svelte";

  const dispatch = createEventDispatcher();

  let posts = [];
  let comments = {};
  let showComments = {};
  let newComment = {};
  let commentImage = {};
  let commentSubmitting = {};
  let expandedPosts = {};
  let feedError = "";
  let lightbox;
  const POST_PREVIEW_LIMIT = 150;

  async function loadPosts() {
    try {
      posts = await api("/posts");
      if (!Array.isArray(posts)) posts = [];
    } catch (e) {
      console.error(e);
      posts = [];
    }
  }

  async function loadComments(postId) {
    try {
      comments[postId] = await api(`/comments?post_id=${postId}`);
    } catch (e) {
      console.error(e);
    }
  }

  function toggleComments(postId) {
    showComments[postId] = !showComments[postId];
    if (showComments[postId]) {
      loadComments(postId);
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
      await loadComments(postId);
    } catch (e) {
      feedError = e.message || "Could not add your comment.";
    } finally {
      commentSubmitting[postId] = false;
    }
  }

  function privacyLabel(p) {
    if (p === "almost_private") return "🔒 Followers";
    if (p === "private") return "🔐 Selected";
    return "🌍 Public";
  }

  function isLongPost(content) {
    return typeof content === "string" && content.length > POST_PREVIEW_LIMIT;
  }

  function displayedPostContent(post) {
    const content = post?.content || "";
    if (!isLongPost(content) || expandedPosts[post.id]) return content;
    return content.slice(0, POST_PREVIEW_LIMIT).trimEnd() + "...";
  }

  function getPostMedia(post) {
    const media = Array.isArray(post?.media) ? post.media : [];
    if (media.length > 0) return media;
    if (post?.image) return [{ url: post.image, type: "image" }];
    return [];
  }

  function togglePostExpanded(postId) {
    expandedPosts = { ...expandedPosts, [postId]: !expandedPosts[postId] };
  }

  onMount(() => {
    loadPosts();
  });
</script>

<div class="composer">
  <div class="composer-body composer-cta">
    <p>Create your post from the dedicated New Post page.</p>
    <button class="post-btn" on:click={() => dispatch("newPost")}>Create New Post</button>
  </div>
</div>

{#if feedError}
  <p class="feed-error" role="alert">{feedError}</p>
{/if}

<!-- Posts -->
<div class="feed">
  {#each posts as post}
    <div class="post">
      <div class="post-left">
        <div class="post-avatar">
          {#if post.author.avatar}
            <img src={fileUrl(post.author.avatar)} alt="Avatar" />
          {:else}
            {post.author.name.charAt(0).toUpperCase()}
          {/if}
        </div>
      </div>
      <div class="post-right">
        <div class="post-header">
          <span class="post-author">{post.author.name}</span>
          <span class="post-badge">{privacyLabel(post.privacy)}</span>
          <span class="post-time">{post.createdAt}</span>
        </div>

        {#if post.content}
          <p class="post-text whitespace-pre-wrap">{displayedPostContent(post)}</p>
          {#if isLongPost(post.content)}
            <button type="button" class="show-more-btn" on:click={() => togglePostExpanded(post.id)}>
              {expandedPosts[post.id] ? "Show less" : "Show all"}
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
                    <img src={fileUrl(media.url)} alt="Post" />
                  </button>
                {/if}
              </div>
            {/each}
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
                {#if comment.content}<span class="comment-text">{comment.content}</span>{/if}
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

  {#if posts.length === 0}
    <div class="empty-feed">
      <p>No posts yet. Be the first to post something!</p>
    </div>
  {/if}
</div>

<ImageLightbox bind:this={lightbox} />

<style>
  .composer {
    display: flex;
    gap: 14px;
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-lg);
    padding: 20px;
    margin: 0 auto 18px;
    width: 100%;
    box-shadow: var(--card-shadow);
    animation: rise-in 340ms ease-out;
  }

  .composer-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .composer-cta {
    align-items: center;
    justify-content: space-between;
    gap: 14px;
  }

  .composer-cta p {
    margin: 0;
    color: var(--muted);
    font-size: 14px;
  }

  .post-btn {
    padding: 9px 22px;
    border: none;
    border-radius: 999px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    font-size: 13px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    transition: transform 0.2s, box-shadow 0.2s;
    width: auto;
  }

  .post-btn:hover {
    transform: translateY(-1px);
    box-shadow: 0 0 18px var(--primary-glow);
  }

  .post-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    flex-direction: column;
    gap: 0;
    width: 100%;
    margin: 0 auto;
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
    text-transform: uppercase;
    letter-spacing: 0.05em;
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

  .post-time {
    font-size: 12px;
    color: var(--muted);
    margin-left: auto;
  }

  .post-text {
    margin: 0 0 10px 0;
    font-size: 14px;
    line-height: 1.7;
    color: #d6e8f7;
    word-wrap: break-word;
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

  .post-actions {
    display: flex;
    gap: 4px;
    margin-bottom: 4px;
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
    transition: all 0.2s;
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
    color: #E6EDF3;
  }

  .comment-text {
    color: #c4d9eb;
    flex: 1;
    word-wrap: break-word;
  }

  .comment-time {
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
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
    color: var(--text);
    margin: 0;
  }

  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-send {
    padding: 8px 14px;
    border: none;
    border-radius: 999px;
    background: rgba(59, 130, 246, 0.16);
    color: #E6EDF3;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    transition: background 0.2s;
    width: auto;
    white-space: nowrap;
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

  .empty-feed {
    text-align: center;
    padding: 56px 22px;
    color: var(--muted);
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-md);
    box-shadow: var(--card-shadow);
  }

  .empty-feed p {
    margin: 0;
    font-size: 15px;
  }

  @media (max-width: 640px) {
    .composer {
      border-radius: var(--radius-md);
      padding: 14px;
    }

    .post {
      border-radius: var(--radius-md);
      padding: 14px;
    }

    .post-btn,
    .comment-send {
      padding-inline: 14px;
    }
  }
</style>
