<script>
  import { api, fileUrl } from "../api";
  import { showAlert } from "../stores/dialogStore.js";
  import ImageLightbox from "./ImageLightbox.svelte";

  export let groupId;
  export let groupTitle = "";
  export let members = [];
  export let userId = 0;
  export let myRole = "";

  function initial(name) {
    if (!name) return '?';
    return name.split(' ').map(word => word[0]).join('').toUpperCase().slice(0, 2);
  }

  let groupPosts = [];
  let groupPostComments = {};
  let showPostComments = {};
  let newGroupPost = "";
  let groupPostImage = null;
  let groupPostImageError = "";
  let newGroupComment = {};
  let groupCommentImage = {};
  let groupCommentImageError = {};
  let isPosting = false;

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

  async function handleGroupCommentImageChange(postId, e) {
    groupCommentImageError = { ...groupCommentImageError, [postId]: "" };
    const t = /** @type {HTMLInputElement} */ (e.target);
    const file = t.files[0];
    t.value = "";
    if (!file) return;
    if (!ALLOWED_COMMENT_IMAGE_TYPES.includes(file.type)) {
      groupCommentImageError = { ...groupCommentImageError, [postId]: "Only JPG, PNG, or GIF files are allowed." };
      return;
    }
    if (file.size > MAX_COMMENT_IMAGE_SIZE) {
      groupCommentImageError = { ...groupCommentImageError, [postId]: "File must be 20MB or less." };
      return;
    }
    try {
      await validateCommentImage(file);
      groupCommentImage = { ...groupCommentImage, [postId]: file };
    } catch {
      groupCommentImageError = { ...groupCommentImageError, [postId]: "Invalid image file." };
    }
  }
  let commentSubmitting = {};
  let expandedPosts = {};
  let currentMember = null;
  let lightbox;
  let lastGroupId = null;
  let canViewPosts = false;
  const POST_PREVIEW_LIMIT = 150;
  const POST_MAX_LENGTH = 5000;
  const COMMENT_MAX = 200;

  $: currentMember = members.find(m => m.id === userId) || null;
  $: canViewPosts = myRole === "creator" || myRole === "member";

  $: if (groupId && canViewPosts && groupId !== lastGroupId) {
    lastGroupId = groupId;
    groupPosts = [];
    groupPostComments = {};
    showPostComments = {};
    newGroupPost = "";
    groupPostImage = null;
    newGroupComment = {};
    groupCommentImage = {};
    expandedPosts = {};
    loadGroupPosts();
  }

  async function loadGroupPosts() {
    try {
      groupPosts = await api(`/group-posts?groupId=${groupId}`);
      if (!Array.isArray(groupPosts)) groupPosts = [];
    } catch (e) {
      console.error("Failed to load group posts:", e);
      groupPosts = [];
    }
  }

  async function handleGroupPostImageChange(e) {
    groupPostImageError = "";
    const input = /** @type {HTMLInputElement} */ (e.target);
    const file = input.files?.[0] || null;
    input.value = "";
    if (!file) return;
    if (!ALLOWED_COMMENT_IMAGE_TYPES.includes(file.type)) {
      groupPostImageError = "Only JPG, PNG, or GIF files are allowed.";
      return;
    }
    if (file.size > MAX_COMMENT_IMAGE_SIZE) {
      groupPostImageError = "File must be 20MB or less.";
      return;
    }
    try {
      await validateCommentImage(file);
      groupPostImage = file;
    } catch {
      groupPostImageError = "Invalid image file.";
    }
  }

  async function createGroupPost() {
    if (isPosting || (!newGroupPost.trim() && !groupPostImage)) return;
    if (newGroupPost.length > POST_MAX_LENGTH) {
      showAlert(`Post cannot exceed ${POST_MAX_LENGTH} characters.`);
      return;
    }
    isPosting = true;
    try {
      const form = new FormData();
      form.append("groupId", String(groupId));
      form.append("content", newGroupPost);
      if (groupPostImage) form.append("image", groupPostImage);

      await api("/group-posts", {
        method: "POST",
        body: form,
      });
      newGroupPost = "";
      groupPostImage = null;
      await loadGroupPosts();
    } catch (e) {
      showAlert(e.message || "Failed to create post.");
    } finally {
      isPosting = false;
    }
  }

  async function loadGroupPostComments(postId) {
    try {
      groupPostComments[postId] = await api(`/group-post-comments?postId=${postId}`);
      if (!Array.isArray(groupPostComments[postId])) groupPostComments[postId] = [];
    } catch (e) {
      console.error("Failed to load comments:", e);
    }
  }

  function togglePostComments(postId) {
    showPostComments[postId] = !showPostComments[postId];
    if (showPostComments[postId]) {
      loadGroupPostComments(postId);
    }
  }

  async function toggleGroupPostLike(postIndex, type) {
    if (postIndex < 0 || postIndex >= groupPosts.length) return;

    const post = groupPosts[postIndex];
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
        await api("/group-post-like", {
          method: "DELETE",
          body: JSON.stringify({ post_id: post.id, type })
        });
      } else {
        // Add or change like
        await api("/group-post-like", {
          method: "POST",
          body: JSON.stringify({ post_id: post.id, type })
        });
      }
      // Update the specific post
      groupPosts[postIndex] = groupPosts[postIndex];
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

  function displayedPostContent(content, isExpanded) {
    const safeContent = typeof content === "string" ? content : "";
    if (!isLongPost(safeContent) || isExpanded) return safeContent;
    return safeContent.slice(0, POST_PREVIEW_LIMIT).trimEnd() + "...";
  }

  function togglePostExpanded(postId) {
    expandedPosts = { ...expandedPosts, [postId]: !expandedPosts[postId] };
  }

  async function addGroupPostComment(postId) {
    const text = newGroupComment[postId] || "";
    if ((!text.trim() && !groupCommentImage[postId]) || commentSubmitting[postId]) return;
    if (text.length > COMMENT_MAX) return;
    commentSubmitting[postId] = true;
    try {
      const form = new FormData();
      form.append("postId", String(postId));
      form.append("content", newGroupComment[postId] || "");
      if (groupCommentImage[postId]) form.append("image", groupCommentImage[postId]);

      await api("/group-post-comments", {
        method: "POST",
        body: form,
      });
      newGroupComment[postId] = "";
      groupCommentImage[postId] = null;
      
      // Increment comment count
      const postIndex = groupPosts.findIndex(p => p.id === postId);
      if (postIndex !== -1) {
        groupPosts[postIndex].commentCount++;
      }

      await loadGroupPostComments(postId);
    } catch (e) {
      showAlert(e.message || "Failed to add comment.");
    } finally {
      commentSubmitting[postId] = false;
    }
  }
</script>

{#if myRole === "creator" || myRole === "member"}
  <div class="group-posts-section">
    <h4 class="section-label">Posts ({groupPosts.length})</h4>

    <div class="composer">
      <div class="composer-avatar">
        <div class="avatar-circle">
          {#if currentMember?.avatar}
            <img src={fileUrl(currentMember.avatar)} alt="Avatar" />
          {:else if currentMember?.name}
            {currentMember.name.charAt(0).toUpperCase()}
          {:else if groupTitle}
            {groupTitle.charAt(0).toUpperCase()}
          {:else}
            U
          {/if}
        </div>
      </div>
      <div class="composer-body">
        <textarea
          bind:value={newGroupPost}
          placeholder="Share something with the group..."
          class="composer-textarea"
          maxlength={POST_MAX_LENGTH}
          rows="3"
        ></textarea>
        <div class="composer-footer">
          <div class="composer-left">
            <label class="attach-btn" for="group-post-image">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
                <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
              </svg>
              {groupPostImage ? groupPostImage.name : "MEDIA"}
            </label>
            <input id="group-post-image" type="file" accept=".jpg,.jpeg,.png,.gif,image/jpeg,image/png,image/gif" on:change={handleGroupPostImageChange} style="display:none" />
            {#if groupPostImageError}<span class="post-img-error">{groupPostImageError}</span>{/if}
            <span class="composer-note">Members only</span>
          </div>
          <button on:click={createGroupPost} class="post-btn" disabled={isPosting}>
            {isPosting ? "Posting..." : "Post"}
          </button>
        </div>
      </div>
    </div>

    <div class="feed">
      {#if groupPosts.length === 0}
        <div class="empty-feed">
          <p>No posts yet.</p>
        </div>
      {:else}
        {#each groupPosts as post}
          <div class="post">
            <div class="post-left">
              <div class="post-avatar">
                {#if post.avatar}
                  <img src={fileUrl(post.avatar)} alt="Avatar" />
                {:else}
                  {post.author.charAt(0).toUpperCase()}
                {/if}
              </div>
            </div>
            <div class="post-right">
              <div class="post-header">
                <span class="post-author">@{post.author}</span>
                <span class="post-badge">Group</span>
                <span class="post-time">{post.createdAt}</span>
              </div>

              {#if post.content}
                <p class="post-text whitespace-pre-wrap">{displayedPostContent(post.content, expandedPosts[post.id])}</p>
                {#if isLongPost(post.content)}
                  <button type="button" class="action-btn" on:click={() => togglePostExpanded(post.id)}>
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
                <button on:click={() => toggleGroupPostLike(groupPosts.indexOf(post), 'like')} class="action-btn" class:active={post.userLikeType === 'like'}>
                  <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                    <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
                  </svg>
                  {post.likes > 0 ? post.likes : 'Like'}
                </button>
                <button on:click={() => toggleGroupPostLike(groupPosts.indexOf(post), 'dislike')} class="action-btn" class:active={post.userLikeType === 'dislike'}>
                  <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                    <path d="M12 2.65L13.45 4C18.6 8.14 22 11.22 22 15.5 22 18.58 19.58 21 16.5 21c-1.74 0-3.41-.81-4.5-2.09C11.91 20.19 10.24 21 8.5 21 5.42 21 3 18.58 3 15.5c0-3.78 3.4-6.86 8.55-11.54L12 2.65z"/>
                  </svg>
                  {post.dislikes > 0 ? post.dislikes : 'Dislike'}
                </button>
                <button on:click={() => togglePostComments(post.id)} class="action-btn">
                  <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
                    <path d="M21.99 4c0-1.1-.89-2-1.99-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h14l4 4-.01-18z"/>
                  </svg>
                  {#if post.commentCount > 0}
                    {post.commentCount} {post.commentCount === 1 ? "comment" : "comments"}
                  {:else}
                    Comment
                  {/if}
                </button>
              </div>

              {#if showPostComments[post.id]}
                <div class="comments">
                  {#each groupPostComments[post.id] || [] as comment}
                    <div class="comment">
                      <div class="comment-avatar">
                        {#if comment.avatar}
                          <img src={fileUrl(comment.avatar)} alt={comment.author} />
                        {:else}
                          <span>{initial(comment.author)}</span>
                        {/if}
                      </div>
                      <div class="comment-content">
                        <div class="comment-top">
                          <span class="comment-author">@{comment.author}</span>
                          <span class="comment-time">{comment.createdAt}</span>
                        </div>
                        {#if comment.content}<p class="comment-text">{comment.content}</p>{/if}
                        {#if comment.image}
                          <button type="button" class="comment-img-btn" on:click={() => lightbox?.open(fileUrl(comment.image))}>
                            <img src={fileUrl(comment.image)} alt="comment attachment" class="comment-img" />
                          </button>
                        {/if}
                      </div>
                    </div>
                  {/each}

                  {#if groupCommentImageError[post.id]}
                    <p class="comment-img-error">{groupCommentImageError[post.id]}</p>
                  {/if}
                  {#if groupCommentImage[post.id]}
                    <div class="comment-img-preview">
                      <img src={URL.createObjectURL(groupCommentImage[post.id])} alt="preview" />
                      <button class="remove-preview" on:click={() => groupCommentImage[post.id] = null}>x</button>
                    </div>
                  {/if}

                  <div class="comment-input-row">
                    <label class="comment-attach" for="gcimg-{post.id}" title="Attach image/GIF">
                      <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
                        <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
                      </svg>
                    </label>
                    <input id="gcimg-{post.id}" type="file" accept=".jpg,.jpeg,.png,.gif,image/jpeg,image/png,image/gif" style="display:none"
                      on:change={(e) => handleGroupCommentImageChange(post.id, e)} />
                    <input
                      bind:value={newGroupComment[post.id]}
                      placeholder="Add a comment..."
                      class="comment-input"
                      class:comment-input-over={(newGroupComment[post.id] || '').length > COMMENT_MAX}
                      disabled={commentSubmitting[post.id]}
                      on:keydown={(e) => e.key === 'Enter' && addGroupPostComment(post.id)}
                    />
                    <button on:click={() => addGroupPostComment(post.id)} class="comment-send"
                      disabled={commentSubmitting[post.id] || (newGroupComment[post.id] || '').length > COMMENT_MAX}>
                      {commentSubmitting[post.id] ? "Sending..." : "Reply"}
                    </button>
                  </div>
                  <div class="comment-counter-row">
                    {#if (newGroupComment[post.id] || '').length > COMMENT_MAX}
                      <span class="comment-over-msg">Max {COMMENT_MAX} characters</span>
                    {:else}
                      <span></span>
                    {/if}
                    <span class="comment-counter" class:comment-counter-over={(newGroupComment[post.id] || '').length > COMMENT_MAX}>
                      {(newGroupComment[post.id] || '').length}/{COMMENT_MAX}
                    </span>
                  </div>
                </div>
              {/if}
            </div>
          </div>
        {/each}
      {/if}
    </div>
  </div>
{/if}

<ImageLightbox bind:this={lightbox} />

<style>
  .group-posts-section {
    padding: 16px;
    margin-bottom: 12px;
  }

  .section-label {
    font-size: 13px;
    color: var(--text);
    margin: 0 0 12px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .composer {
    display: flex;
    gap: 14px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-lg);
    padding: 18px;
    margin: 0 0 14px;
    width: 100%;
    box-shadow: var(--card-shadow);
  }

  .composer-avatar {
    flex-shrink: 0;
  }

  .avatar-circle {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.05rem;
    font-weight: 700;
  }

  .avatar-circle img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    display: block;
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
    border-bottom: 1px solid var(--border-subtle);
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
    color: var(--placeholder);
  }

  .composer-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid var(--border-subtle);
    padding-top: 10px;
  }

  .composer-left {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  .composer-note {
    font-size: 12px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }

  .attach-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text-2);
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
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--primary-subtle);
  }

  .post-btn {
    padding: 9px 22px;
    border: none;
    border-radius: 999px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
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
    transform: none;
    box-shadow: none;
  }

  .feed {
    display: flex;
    flex-direction: column;
    gap: 0;
    width: 100%;
    margin: 0 auto;
  }

  .post {
    display: flex;
    gap: 12px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 18px;
    margin-bottom: 14px;
    transition: border-color 0.2s, transform 0.2s;
    box-shadow: var(--card-shadow);
  }

  .post:hover {
    border-color: var(--card-hover-border);
    box-shadow: var(--card-shadow), var(--card-hover);
    transform: translateY(-2px);
  }

  .post-left {
    flex-shrink: 0;
  }

  .post-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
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
    color: var(--text);
    font-size: 15px;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .post-badge {
    font-size: 11px;
    padding: 3px 10px 3px 8px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--muted);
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
    background: var(--primary);
    box-shadow: 0 0 8px var(--primary-glow);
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
    color: var(--text-2);
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .post-img-wrap {
    margin-bottom: 10px;
    border-radius: 14px;
    overflow: hidden;
    border: 1px solid var(--border);
    background: var(--bg-deep);
    width: min(100%, 420px);
    height: 220px;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: var(--shadow-md);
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
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.03em;
    transition: all 0.2s;
    width: auto;
  }

  .action-btn:hover {
    border-color: var(--primary-border);
    color: var(--primary);
    background: var(--nav-hover-bg);
  }

  .comments {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--border-subtle);
  }

  .comment {
    display: flex;
    gap: 10px;
    align-items: flex-start;
    padding: 8px 0;
    font-size: 13px;
  }

  .comment-avatar {
    width: 30px;
    height: 30px;
    border-radius: 50%;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text-2);
    font-size: 0.75rem;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .comment-avatar img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    display: block;
  }

  .comment-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }

  .comment-top {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .comment-author {
    font-weight: 700;
    color: var(--text);
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .comment-text {
    color: var(--text-2);
    word-break: break-word;
    overflow-wrap: anywhere;
    margin: 0;
    padding: 0;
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
    border: 1.5px solid var(--input-border);
    border-radius: 999px;
    font-size: 13px;
    background: var(--input-bg);
    color: var(--text);
    margin: 0;
  }

  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .comment-input-over {
    border-color: var(--danger) !important;
  }

  .comment-counter-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 2px 4px 0;
  }

  .comment-counter {
    font-size: 11px;
    color: var(--muted);
  }

  .comment-counter-over {
    color: var(--danger);
    font-weight: 600;
  }

  .comment-over-msg {
    font-size: 11px;
    color: var(--danger);
    font-weight: 500;
  }

  .comment-send {
    padding: 8px 14px;
    border: 1px solid var(--primary-border);
    border-radius: 999px;
    background: var(--primary-subtle);
    color: var(--primary);
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    transition: background 0.2s;
    width: auto;
    white-space: nowrap;
  }

  .comment-send:hover {
    background: var(--nav-active-bg);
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
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    cursor: pointer;
    transition: background 0.2s;
  }

  .comment-attach:hover {
    background: var(--nav-active-bg);
  }

  .comment-img-error {
    margin: 0 0 4px 0;
    font-size: 11px;
    color: var(--danger);
  }

  .post-img-error {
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
    border-radius: 8px;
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
    border-radius: 8px;
    border: 1px solid var(--primary-border);
    margin: 4px 0;
    display: block;
  }

  .empty-feed {
    text-align: center;
    padding: 32px 18px;
    color: var(--muted);
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    box-shadow: var(--card-shadow);
  }

  .empty-feed p {
    margin: 0;
    font-size: 14px;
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
  }
</style>
