<script>
  import { createEventDispatcher, onDestroy } from "svelte";
  import { api } from "../api";

  const dispatch = createEventDispatcher();

  const POST_MAX_LENGTH = 5000;
  const MAX_MEDIA_FILES = 10;
  const MAX_FILE_SIZE_BYTES = 20 * 1024 * 1024;
  const MAX_IMAGE_WIDTH = 4096;
  const MAX_IMAGE_HEIGHT = 4096;
  const ALLOWED_IMAGE_TYPES = ["image/jpeg", "image/png", "image/gif"];
  const ALLOWED_VIDEO_TYPES = ["video/mp4", "video/webm", "video/quicktime"];
  const ALLOWED_FORMATS_TEXT = "JPG, PNG, GIF, MP4, WEBM, MOV";

  let content = "";
  let privacy = "public";
  let followers = [];
  let selectedViewers = [];
  let showViewerPicker = false;
  let mediaFiles = [];
  let mediaPreviews = [];
  let error = "";
  let isSubmitting = false;

  function fileFingerprint(file) {
    return `${file.name}|${file.size}|${file.type}|${file.lastModified}`;
  }

  function clearPreviewUrls() {
    for (const p of mediaPreviews) {
      if (p.url) URL.revokeObjectURL(p.url);
    }
  }

  onDestroy(() => {
    clearPreviewUrls();
  });

  async function loadFollowers() {
    try {
      const res = await api("/my-followers");
      followers = Array.isArray(res) ? res : [];
    } catch {
      followers = [];
    }
  }

  function onPrivacyChange(nextPrivacy) {
    privacy = nextPrivacy;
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

  function readImageDimensions(file) {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(file);
      const img = new Image();
      img.onload = () => {
        const dims = { width: img.naturalWidth, height: img.naturalHeight };
        URL.revokeObjectURL(url);
        resolve(dims);
      };
      img.onerror = () => {
        URL.revokeObjectURL(url);
        reject(new Error("Invalid image file."));
      };
      img.src = url;
    });
  }

  async function validateMedia(files) {
    if (files.length > MAX_MEDIA_FILES) {
      throw new Error(`You can upload up to ${MAX_MEDIA_FILES} files.`);
    }

    for (const file of files) {
      const isImage = ALLOWED_IMAGE_TYPES.includes(file.type);
      const isVideo = ALLOWED_VIDEO_TYPES.includes(file.type);
      if (!isImage && !isVideo) {
        throw new Error(`Unsupported format. Allowed formats: ${ALLOWED_FORMATS_TEXT}.`);
      }
      if (file.size > MAX_FILE_SIZE_BYTES) {
        throw new Error(`Each file must be ${MAX_FILE_SIZE_BYTES / (1024 * 1024)} MB or less.`);
      }
      if (isImage) {
        const { width, height } = await readImageDimensions(file);
        if (width > MAX_IMAGE_WIDTH || height > MAX_IMAGE_HEIGHT) {
          throw new Error(
            `Image resolution must be ${MAX_IMAGE_WIDTH}x${MAX_IMAGE_HEIGHT} or lower.`
          );
        }
      }
    }
  }

  async function handleMediaChange(event) {
    error = "";
    const input = /** @type {HTMLInputElement} */ (event.target);
    const files = Array.from(input.files || []);
    if (files.length === 0) return;

    const seen = new Set(mediaFiles.map(fileFingerprint));
    const uniqueIncoming = [];
    let duplicateCount = 0;
    for (const file of files) {
      const fp = fileFingerprint(file);
      if (seen.has(fp)) {
        duplicateCount += 1;
        continue;
      }
      seen.add(fp);
      uniqueIncoming.push(file);
    }

    const merged = [...mediaFiles, ...uniqueIncoming];
    try {
      await validateMedia(merged);
      clearPreviewUrls();
      mediaFiles = merged;
      mediaPreviews = mediaFiles.map((f) => ({
        file: f,
        type: f.type.startsWith("video/") ? "video" : "image",
        url: URL.createObjectURL(f),
      }));
      input.value = "";
      if (duplicateCount > 0) {
        error = `${duplicateCount} duplicate file${duplicateCount > 1 ? "s were" : " was"} skipped.`;
      }
    } catch (e) {
      error = e.message || "Invalid media files.";
    }
  }

  function removeMedia(index) {
    const target = mediaPreviews[index];
    if (target?.url) URL.revokeObjectURL(target.url);
    mediaFiles = mediaFiles.filter((_, i) => i !== index);
    mediaPreviews = mediaPreviews.filter((_, i) => i !== index);
  }

  async function submitPost() {
    if (isSubmitting) return;
    error = "";

    if (!content.trim() && mediaFiles.length === 0) {
      error = "Write something or upload at least one media file.";
      return;
    }
    if (content.length > POST_MAX_LENGTH) {
      error = `Post cannot exceed ${POST_MAX_LENGTH} characters.`;
      return;
    }
    if (privacy === "private" && selectedViewers.length === 0) {
      error = "Select at least one follower for a private post.";
      return;
    }

    isSubmitting = true;
    try {
      const form = new FormData();
      form.append("content", content);
      form.append("privacy", privacy);
      if (privacy === "private") {
        form.append("viewers", selectedViewers.join(","));
      }
      for (const file of mediaFiles) {
        form.append("media", file);
      }
      // Compatibility fallback: old servers only read the "image" field.
      const fallbackImage = mediaFiles.find((f) => f.type.startsWith("image/"));
      if (fallbackImage) {
        form.append("image", fallbackImage);
      }
      await api("/posts", { method: "POST", body: form });
      clearPreviewUrls();
      mediaFiles = [];
      mediaPreviews = [];
      content = "";
      privacy = "public";
      selectedViewers = [];
      showViewerPicker = false;
      dispatch("created");
    } catch (e) {
      error = e.message || "Failed to create post.";
    } finally {
      isSubmitting = false;
    }
  }
</script>

<div class="new-post-card">
  <h2>Create New Post</h2>

  <textarea
    bind:value={content}
    class="post-input"
    placeholder="Share what's on your mind..."
    maxlength={POST_MAX_LENGTH}
    rows="5"
  ></textarea>
  <div class="char-count">{content.length}/{POST_MAX_LENGTH}</div>

  <div class="privacy-row">
    <button class="priv-btn" class:active={privacy === "public"} on:click={() => onPrivacyChange("public")}>Public</button>
    <button class="priv-btn" class:active={privacy === "almost_private"} on:click={() => onPrivacyChange("almost_private")}>Followers</button>
    <button class="priv-btn" class:active={privacy === "private"} on:click={() => onPrivacyChange("private")}>Selected</button>
  </div>

  {#if showViewerPicker}
    <div class="viewer-picker">
      <p class="picker-label">Choose followers who can see this post:</p>
      {#if followers.length === 0}
        <p class="picker-empty">You have no followers yet.</p>
      {:else}
        <div class="viewer-chips">
          {#each followers as f}
            <button class="viewer-chip" class:selected={selectedViewers.includes(f.id)} on:click={() => toggleViewer(f.id)}>
              {f.nickname || (f.firstName + " " + f.lastName)}
              {#if selectedViewers.includes(f.id)} ✓{/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  <div class="media-upload-row">
    <label class="attach-btn" for="new-post-media" title="upload images|videos" aria-label="upload images|videos">
      <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor" aria-hidden="true">
        <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
      </svg>
      <span>Media</span>
    </label>
    <input id="new-post-media" type="file" accept=".jpg,.jpeg,.png,.gif,.mp4,.webm,.mov,image/jpeg,image/png,image/gif,video/mp4,video/webm,video/quicktime" multiple on:change={handleMediaChange} style="display:none" />
    <span class="help">Up to {MAX_MEDIA_FILES} files, {MAX_FILE_SIZE_BYTES / (1024 * 1024)}MB each. Formats: {ALLOWED_FORMATS_TEXT}</span>
  </div>

  {#if mediaPreviews.length > 0}
    <div class="media-grid" class:single={mediaPreviews.length === 1}>
      {#each mediaPreviews as media, index}
        <div class="media-item">
          {#if media.type === "video"}
            <!-- svelte-ignore a11y_media_has_caption -->
            <video src={media.url} controls preload="metadata"></video>
          {:else}
            <img src={media.url} alt="preview" />
          {/if}
          <button class="remove-media" on:click={() => removeMedia(index)} aria-label="Remove media">✕</button>
        </div>
      {/each}
    </div>
  {/if}

  {#if error}
    <p class="error" role="alert">{error}</p>
  {/if}

  <div class="actions">
    <button class="create-btn" on:click={submitPost} disabled={isSubmitting}>
      {isSubmitting ? "Posting..." : "Publish"}
    </button>
  </div>
</div>

<style>
  .new-post-card {
    background: var(--card-bg);
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: var(--radius-lg);
    padding: 18px;
    box-shadow: var(--card-shadow);
    width: min(100%, 760px);
    margin: 0 auto;
  }

  h2 {
    margin: 0 0 12px;
    color: #e6edf3;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    font-size: 1rem;
  }

  .post-input {
    width: 100%;
    min-height: 140px;
    resize: vertical;
  }

  .char-count {
    margin-top: 6px;
    text-align: right;
    font-size: 12px;
    color: var(--muted);
  }

  .privacy-row {
    margin-top: 12px;
    display: flex;
    gap: 8px;
  }

  .priv-btn {
    border: 1px solid rgba(255, 255, 255, 0.08);
    background: #0c1522;
    color: #9aa4af;
    border-radius: 999px;
    padding: 7px 14px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    width: auto;
  }

  .priv-btn.active {
    border-color: rgba(59, 130, 246, 0.36);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.08);
  }

  .viewer-picker {
    margin-top: 12px;
    border: 1px solid rgba(120, 160, 255, 0.1);
    border-radius: 12px;
    padding: 12px;
  }

  .picker-label {
    margin: 0 0 8px;
    color: #9fb8cd;
    font-size: 12px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .viewer-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .viewer-chip {
    border: 1px solid #234057;
    background: #0c1522;
    color: #9aa4af;
    border-radius: 999px;
    padding: 6px 12px;
    font-size: 12px;
    width: auto;
  }

  .viewer-chip.selected {
    border-color: var(--primary);
    color: var(--primary);
    background: rgba(59, 130, 246, 0.12);
  }

  .media-upload-row {
    margin-top: 12px;
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .attach-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border: 1px solid rgba(59, 130, 246, 0.28);
    border-radius: 999px;
    background: rgba(59, 130, 246, 0.08);
    color: var(--primary);
    padding: 7px 14px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    cursor: pointer;
  }

  .help {
    color: var(--muted);
    font-size: 12px;
  }

  .media-grid {
    margin-top: 12px;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 10px;
  }

  .media-grid.single {
    grid-template-columns: minmax(200px, 420px);
  }

  .media-item {
    position: relative;
    border-radius: 12px;
    overflow: hidden;
    border: 1px solid rgba(120, 160, 255, 0.12);
    background: #08111c;
    min-height: 120px;
  }

  .media-item img,
  .media-item video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .remove-media {
    position: absolute;
    top: 6px;
    right: 6px;
    border: none;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.65);
    color: #fff;
    font-size: 12px;
    line-height: 1;
    width: auto;
    padding: 0 7px;
  }

  .error {
    margin: 12px 0 0;
    color: #ff7f88;
    font-size: 13px;
  }

  .actions {
    margin-top: 12px;
    display: flex;
    justify-content: flex-end;
  }

  .create-btn {
    border: none;
    border-radius: 999px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    padding: 9px 18px;
    font-size: 13px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    width: auto;
  }

  .create-btn:disabled {
    opacity: 0.65;
    cursor: not-allowed;
  }
</style>
