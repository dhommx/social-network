<script>
  import { api, fileUrl } from "../api";
  import { onMount } from "svelte";
  import { createEventDispatcher } from 'svelte';
  import ImageLightbox from "../components/ImageLightbox.svelte";

  const dispatch = createEventDispatcher();

  let posts = [];
  let newPost = "";
  let imageFile;
  let comments = {};
  let showComments = {};
  let newComment = {};
  let commentImage = {};
  let commentSubmitting = {};
  let expandedPosts = {};
  let feedError = "";
  let isPosting = false;
  let lightbox;
  const POST_PREVIEW_LIMIT = 150;
  const POST_MAX_LENGTH = 5000;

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
    if (isPosting) return;
    if (newPost.length > POST_MAX_LENGTH) {
      feedError = `Post cannot exceed ${POST_MAX_LENGTH} characters.`;
      return;
    }
    if (!newPost.trim() && !imageFile) {
      feedError = "Write something or attach an image before posting.";
      return;
    }
    if (privacy === "private" && selectedViewers.length === 0) {
      feedError = "Select at least one follower for a private post.";
      return;
    }

    isPosting = true;
    feedError = "";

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
      await loadPosts();
    } catch (e) {
      feedError = e.message || "Failed to publish post. Please try again.";
    } finally {
      isPosting = false;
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

  function togglePostExpanded(postId) {
    expandedPosts = { ...expandedPosts, [postId]: !expandedPosts[postId] };
  }

  onMount(() => {
    loadPosts();
  });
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
      maxlength={POST_MAX_LENGTH}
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
      <button on:click={createPost} class="post-btn" disabled={isPosting}>
        {isPosting ? "Posting..." : "Post"}
      </button>
    </div>

    {#if feedError}
      <p class="feed-error" role="alert">{feedError}</p>
    {/if}
  </div>
</div>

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

        {#if post.image}
          <div class="post-img-wrap">
            <button
              type="button"
              class="img-focus-btn"
              on:click={() => lightbox?.open(fileUrl(post.image))}
              aria-label="Open image"
            >
              <img src={fileUrl(post.image)} alt="Post" />
            </button>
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

  .composer-avatar {
    flex-shrink: 0;
  }

  .avatar-circle {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 1px solid rgba(59, 130, 246, 0.4);
    background: rgba(59, 130, 246, 0.08);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.05rem;
    font-weight: 700;
    text-shadow: 0 0 10px rgba(59, 130, 246, 0.4);
  }

  .composer-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .composer-textarea {
    width: 100%;
    padding: 12px 0;
    border: none;
    border-bottom: 1px solid #1d3146;
    border-radius: 0;
    font-size: 17px;
    font-family: inherit;
    color: var(--text);
    background: transparent;
    resize: none;
    outline: none;
    box-shadow: none;
    margin: 0;
  }

  .composer-textarea:focus {
    border-bottom-color: var(--primary);
    box-shadow: none;
    background: transparent;
  }

  .composer-textarea::placeholder {
    color: #67819c;
  }

  .composer-privacy {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .priv-btn {
    padding: 6px 14px;
    border: 1px solid #234057;
    border-radius: 999px;
    background: #0F141B;
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    transition: all 0.2s;
    width: auto;
  }

  .priv-btn:hover {
    border-color: var(--primary);
    color: var(--primary);
  }

  .priv-btn.active {
    border-color: rgba(59, 130, 246, 0.55);
    background: rgba(59, 130, 246, 0.14);
    color: var(--primary);
    box-shadow: inset 0 0 0 1px rgba(59, 130, 246, 0.15);
  }

  .viewer-picker {
    background: #0c1522;
    border: 1px solid #20374b;
    border-radius: var(--radius-sm);
    padding: 12px;
  }

  .picker-label {
    font-size: 12px;
    font-weight: 600;
    color: #a7c2dd;
    letter-spacing: 0.03em;
    margin: 0 0 8px 0;
    text-transform: uppercase;
  }

  .picker-empty {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  .viewer-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .viewer-chip {
    padding: 6px 12px;
    border: 1px solid rgba(255,255,255,0.06);
    border-radius: 999px;
    background: #0f1b2a;
    color: #9bb5cd;
    font-size: 12px;
    transition: all 0.2s;
    width: auto;
  }

  .viewer-chip.selected {
    background: rgba(59, 130, 246, 0.16);
    border-color: var(--primary);
    color: #c8fffb;
  }

  .composer-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid #1c3044;
    padding-top: 10px;
  }

  .attach-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    color: #8fb2ce;
    font-size: 13px;
    cursor: pointer;
    padding: 7px 12px;
    border: 1px solid transparent;
    border-radius: 999px;
    transition: all 0.2s;
    max-width: 170px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .attach-btn:hover {
    border-color: rgba(59, 130, 246, 0.32);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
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
