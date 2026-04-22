<script>
  import { onMount, onDestroy } from "svelte";

  export let src = "";
  export let poster = undefined;

  let container;
  let video;

  // State
  let playing = false;
  let loading = true;
  let buffering = false;
  let currentTime = 0;
  let duration = 0;
  let durationKnown = false;   // true once loadedmetadata fires
  let bufferedEnd = 0;
  let volume = 1;
  let muted = false;
  let fullscreen = false;
  let showControls = true;
  let showVolume = false;
  let showCenterPulse = false;
  let centerPulsePlay = true;  // whether the pulse icon is play or pause
  let ended = false;

  // Seeking
  let seeking = false;
  let progressEl;
  let hoverTime = 0;
  let hoverPct = 0;
  let showHoverTime = false;

  // Touch seeking
  let touchSeeking = false;

  // Volume drag
  let volumeDragging = false;
  let volumeEl;

  let hideTimer;

  // ─── Helpers ───────────────────────────────────────────────
  function fmt(s) {
    if (!isFinite(s) || isNaN(s) || s < 0) return "--:--";
    const m = Math.floor(s / 60);
    const sec = Math.floor(s % 60);
    return `${m}:${sec.toString().padStart(2, "0")}`;
  }

  function fmtCurrent(s) {
    if (!isFinite(s) || isNaN(s) || s < 0) return "0:00";
    const m = Math.floor(s / 60);
    const sec = Math.floor(s % 60);
    return `${m}:${sec.toString().padStart(2, "0")}`;
  }

  $: progressPct = duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0;
  $: bufferedPct = duration > 0 ? Math.min(100, (bufferedEnd / duration) * 100) : 0;

  // ─── Controls visibility ───────────────────────────────────
  function bumpControls() {
    showControls = true;
    clearTimeout(hideTimer);
    if (playing) {
      hideTimer = setTimeout(() => { showControls = false; }, 2800);
    }
  }

  function onMouseLeave() {
    showHoverTime = false;
    if (playing) {
      clearTimeout(hideTimer);
      hideTimer = setTimeout(() => { showControls = false; }, 800);
    }
  }

  // ─── Playback ──────────────────────────────────────────────
  function togglePlay() {
    if (!video) return;
    if (ended) {
      // replay from start
      video.currentTime = 0;
      currentTime = 0;
      ended = false;
      video.play();
    } else {
      playing ? video.pause() : video.play();
    }
    centerPulsePlay = !playing;
    flashCenterPulse();
  }

  function flashCenterPulse() {
    showCenterPulse = true;
    setTimeout(() => { showCenterPulse = false; }, 550);
  }

  function skipBy(sec) {
    if (!video || !duration) return;
    video.currentTime = Math.max(0, Math.min(duration, currentTime + sec));
    currentTime = video.currentTime;
  }

  // ─── Progress bar ──────────────────────────────────────────
  function pctFromEvent(e, el) {
    const rect = el.getBoundingClientRect();
    const x = (e.touches ? e.touches[0].clientX : e.clientX) - rect.left;
    return Math.max(0, Math.min(1, x / rect.width));
  }

  function seekTo(e) {
    if (!progressEl || !duration) return;
    const pct = pctFromEvent(e, progressEl);
    video.currentTime = pct * duration;
    currentTime = video.currentTime;
  }

  function onProgressDown(e) {
    seeking = true;
    seekTo(e);
    window.addEventListener("mousemove", onProgressMove);
    window.addEventListener("mouseup", onProgressUp);
  }

  function onProgressMove(e) {
    if (seeking) seekTo(e);
  }

  function onProgressUp() {
    seeking = false;
    window.removeEventListener("mousemove", onProgressMove);
    window.removeEventListener("mouseup", onProgressUp);
  }

  // Touch seeking
  function onProgressTouchStart(e) {
    touchSeeking = true;
    seekTo(e);
  }

  function onProgressTouchMove(e) {
    if (touchSeeking) { e.preventDefault(); seekTo(e); }
  }

  function onProgressTouchEnd() {
    touchSeeking = false;
  }

  // Hover time tooltip
  function onProgressHover(e) {
    if (!progressEl || !duration) return;
    const rect = progressEl.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const pct = Math.max(0, Math.min(1, x / rect.width));
    hoverTime = pct * duration;
    // clamp tooltip so it doesn't overflow edges
    hoverPct = Math.max(4, Math.min(96, pct * 100));
    showHoverTime = true;
  }

  function onProgressLeave() {
    showHoverTime = false;
  }

  // ─── Volume ────────────────────────────────────────────────
  function setVolumeFromEl(e) {
    if (!volumeEl) return;
    const pct = pctFromEvent(e, volumeEl);
    volume = pct;
    muted = pct === 0;
    if (video) { video.volume = volume; video.muted = muted; }
  }

  function onVolumeDown(e) {
    volumeDragging = true;
    setVolumeFromEl(e);
    window.addEventListener("mousemove", onVolumeMove);
    window.addEventListener("mouseup", onVolumeUp);
  }

  function onVolumeMove(e) {
    if (volumeDragging) setVolumeFromEl(e);
  }

  function onVolumeUp() {
    volumeDragging = false;
    window.removeEventListener("mousemove", onVolumeMove);
    window.removeEventListener("mouseup", onVolumeUp);
  }

  function toggleMute() {
    muted = !muted;
    if (video) video.muted = muted;
  }

  // ─── Fullscreen ────────────────────────────────────────────
  function toggleFullscreen() {
    if (!document.fullscreenElement) {
      container?.requestFullscreen?.();
    } else {
      document.exitFullscreen?.();
    }
  }

  function onFullscreenChange() {
    fullscreen = !!document.fullscreenElement;
    bumpControls();
  }

  // ─── Picture-in-Picture ────────────────────────────────────
  let pipSupported = false;
  async function togglePip() {
    if (!video) return;
    try {
      if (document.pictureInPictureElement) {
        await document.exitPictureInPicture();
      } else {
        await video.requestPictureInPicture();
      }
    } catch (_) {}
  }

  // ─── Keyboard ──────────────────────────────────────────────
  function onKeyDown(e) {
    if (!container?.contains(document.activeElement) && document.activeElement !== container) return;
    switch (e.key) {
      case " ": case "k": e.preventDefault(); togglePlay(); break;
      case "f": e.preventDefault(); toggleFullscreen(); break;
      case "m": e.preventDefault(); toggleMute(); break;
      case "ArrowRight": e.preventDefault(); skipBy(10); break;
      case "ArrowLeft":  e.preventDefault(); skipBy(-10); break;
      case "ArrowUp":    e.preventDefault(); volume = Math.min(1, volume + 0.1); if (video) { video.volume = volume; muted = false; video.muted = false; } break;
      case "ArrowDown":  e.preventDefault(); volume = Math.max(0, volume - 0.1); if (video) video.volume = volume; break;
    }
  }

  // ─── Video events ──────────────────────────────────────────
  function onLoadedMetadata() {
    if (video) {
      duration = video.duration;
      durationKnown = isFinite(video.duration) && !isNaN(video.duration);
      loading = false;
    }
  }

  function onTimeUpdate() {
    if (!seeking && !touchSeeking) {
      currentTime = video.currentTime;
    }
    if (video.buffered.length > 0) {
      bufferedEnd = video.buffered.end(video.buffered.length - 1);
    }
  }

  function onDurationChange() {
    if (video && isFinite(video.duration) && !isNaN(video.duration)) {
      duration = video.duration;
      durationKnown = true;
    }
  }

  function onPlay()    { playing = true; ended = false; bumpControls(); }
  function onPause()   { playing = false; showControls = true; clearTimeout(hideTimer); }
  function onEnded()   {
    playing = false;
    ended = true;
    showControls = true;
    clearTimeout(hideTimer);
    // Keep currentTime at duration — don't reset to 0.
    // The ended flag drives the big-play / replay UI.
  }
  function onWaiting() { buffering = true; }
  function onCanPlay() { buffering = false; loading = false; }
  function onLoadedData()  { loading = false; }

  onMount(() => {
    pipSupported = !!document.pictureInPictureEnabled;
    document.addEventListener("fullscreenchange", onFullscreenChange);
    document.addEventListener("keydown", onKeyDown);
  });

  onDestroy(() => {
    document.removeEventListener("fullscreenchange", onFullscreenChange);
    document.removeEventListener("keydown", onKeyDown);
    clearTimeout(hideTimer);
    window.removeEventListener("mousemove", onProgressMove);
    window.removeEventListener("mouseup", onProgressUp);
    window.removeEventListener("mousemove", onVolumeMove);
    window.removeEventListener("mouseup", onVolumeUp);
  });
</script>

<!-- svelte-ignore a11y_media_has_caption -->
<div
  class="vp"
  class:controls-visible={showControls || !playing}
  class:fs={fullscreen}
  bind:this={container}
  on:mousemove={bumpControls}
  on:mouseleave={onMouseLeave}
  tabindex="0"
  role="region"
  aria-label="Video player"
>
  <video
    bind:this={video}
    {src}
    {poster}
    preload="metadata"
    playsinline
    on:loadedmetadata={onLoadedMetadata}
    on:timeupdate={onTimeUpdate}
    on:durationchange={onDurationChange}
    on:play={onPlay}
    on:pause={onPause}
    on:ended={onEnded}
    on:waiting={onWaiting}
    on:canplay={onCanPlay}
    on:loadeddata={onLoadedData}
    on:click={togglePlay}
  ></video>

  <!-- Buffering spinner -->
  {#if buffering && playing}
    <div class="vp-spinner-wrap">
      <div class="vp-spinner"></div>
    </div>
  {/if}

  <!-- Center play/pause pulse -->
  {#if showCenterPulse}
    <div class="vp-center-pulse">
      {#if centerPulsePlay}
        <svg viewBox="0 0 24 24" width="30" height="30" fill="white"><path d="M8 5v14l11-7z"/></svg>
      {:else}
        <svg viewBox="0 0 24 24" width="30" height="30" fill="white"><path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/></svg>
      {/if}
    </div>
  {/if}

  <!-- Big play / replay button when stopped -->
  {#if !playing && !loading}
    <button class="vp-big-play" on:click={togglePlay} aria-label={ended ? "Replay" : "Play"}>
      {#if ended}
        <!-- Replay icon -->
        <svg viewBox="0 0 24 24" width="26" height="26" fill="currentColor">
          <path d="M12 5V1L7 6l5 5V7c3.31 0 6 2.69 6 6s-2.69 6-6 6-6-2.69-6-6H4c0 4.42 3.58 8 8 8s8-3.58 8-8-3.58-8-8-8z"/>
        </svg>
      {:else}
        <svg viewBox="0 0 24 24" width="26" height="26" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
      {/if}
    </button>
  {/if}

  <!-- Controls overlay -->
  <div class="vp-controls">
    <!-- Progress bar -->
    <div
      class="vp-progress"
      bind:this={progressEl}
      on:mousedown={onProgressDown}
      on:mousemove={onProgressHover}
      on:mouseleave={onProgressLeave}
      on:touchstart|passive={onProgressTouchStart}
      on:touchmove={onProgressTouchMove}
      on:touchend={onProgressTouchEnd}
      role="slider"
      aria-label="Seek"
      aria-valuemin="0"
      aria-valuemax={duration}
      aria-valuenow={currentTime}
      tabindex="-1"
    >
      <!-- Hover time tooltip -->
      {#if showHoverTime && durationKnown}
        <div class="vp-hover-time" style="left: {hoverPct}%">{fmt(hoverTime)}</div>
      {/if}

      <div class="vp-track">
        <div class="vp-buffered" style="width: {bufferedPct}%"></div>
        <div class="vp-filled" style="width: {progressPct}%">
          <div class="vp-thumb"></div>
        </div>
      </div>
    </div>

    <!-- Bottom bar -->
    <div class="vp-bar">
      <!-- Play / Pause -->
      <button class="vp-btn" on:click={togglePlay} aria-label={playing ? "Pause" : (ended ? "Replay" : "Play")}>
        {#if playing}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/></svg>
        {:else if ended}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
            <path d="M12 5V1L7 6l5 5V7c3.31 0 6 2.69 6 6s-2.69 6-6 6-6-2.69-6-6H4c0 4.42 3.58 8 8 8s8-3.58 8-8-3.58-8-8-8z"/>
          </svg>
        {:else}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
        {/if}
      </button>

      <!-- Skip back -->
      <button class="vp-btn vp-btn-skip" on:click={() => skipBy(-10)} aria-label="Skip back 10 seconds">
        <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor">
          <path d="M11.99 5V1l-5 5 5 5V7c3.31 0 6 2.69 6 6s-2.69 6-6 6-6-2.69-6-6h-2c0 4.42 3.58 8 8 8s8-3.58 8-8-3.58-8-8-8z"/>
          <text x="6.5" y="15.5" font-size="5.5" font-weight="700" fill="currentColor" text-anchor="middle">10</text>
        </svg>
      </button>

      <!-- Skip forward -->
      <button class="vp-btn vp-btn-skip" on:click={() => skipBy(10)} aria-label="Skip forward 10 seconds">
        <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor">
          <path d="M18 13c0 3.31-2.69 6-6 6s-6-2.69-6-6 2.69-6 6-6v4l5-5-5-5v4c-4.42 0-8 3.58-8 8s3.58 8 8 8 8-3.58 8-8h-2z"/>
          <text x="17.5" y="15.5" font-size="5.5" font-weight="700" fill="currentColor" text-anchor="middle">10</text>
        </svg>
      </button>

      <!-- Time -->
      <span class="vp-time">
        {fmtCurrent(currentTime)}
        <span class="vp-time-sep">/</span>
        {durationKnown ? fmt(duration) : "--:--"}
      </span>

      <div class="vp-spacer"></div>

      <!-- Volume -->
      <div
        class="vp-vol-wrap"
        on:mouseenter={() => (showVolume = true)}
        on:mouseleave={() => { if (!volumeDragging) showVolume = false; }}
      >
        {#if showVolume}
          <div
            class="vp-vol-slider"
            bind:this={volumeEl}
            on:mousedown={onVolumeDown}
            role="slider"
            aria-label="Volume"
            aria-valuemin="0"
            aria-valuemax="1"
            aria-valuenow={muted ? 0 : volume}
            tabindex="-1"
          >
            <div class="vp-vol-track">
              <div class="vp-vol-filled" style="width: {muted ? 0 : volume * 100}%">
                <div class="vp-vol-thumb"></div>
              </div>
            </div>
          </div>
        {/if}
        <button class="vp-btn" on:click={toggleMute} aria-label={muted || volume === 0 ? "Unmute" : "Mute"}>
          {#if muted || volume === 0}
            <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor"><path d="M16.5 12c0-1.77-1.02-3.29-2.5-4.03v2.21l2.45 2.45c.03-.2.05-.41.05-.63zm2.5 0c0 .94-.2 1.82-.54 2.64l1.51 1.51C20.63 14.91 21 13.5 21 12c0-4.28-2.99-7.86-7-8.77v2.06c2.89.86 5 3.54 5 6.71zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06c1.38-.31 2.63-.95 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z"/></svg>
          {:else if volume < 0.5}
            <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor"><path d="M18.5 12c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM5 9v6h4l5 5V4L9 9H5z"/></svg>
          {:else}
            <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor"><path d="M3 9v6h4l5 5V4L7 9H3zm13.5 3c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z"/></svg>
          {/if}
        </button>
      </div>

      <!-- PiP -->
      {#if pipSupported}
        <button class="vp-btn" on:click={togglePip} aria-label="Picture in picture">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
            <path d="M19 7h-8v6h8V7zm2-4H3c-1.1 0-2 .9-2 2v14c0 1.1.9 1.99 2 1.99h18c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm0 16.01H3V4.99h18v14.02z"/>
          </svg>
        </button>
      {/if}

      <!-- Fullscreen -->
      <button class="vp-btn" on:click={toggleFullscreen} aria-label={fullscreen ? "Exit fullscreen" : "Fullscreen"}>
        {#if fullscreen}
          <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor"><path d="M5 16h3v3h2v-5H5v2zm3-8H5v2h5V5H8v3zm6 11h2v-3h3v-2h-5v5zm2-11V5h-2v5h5V8h-3z"/></svg>
        {:else}
          <svg viewBox="0 0 24 24" width="17" height="17" fill="currentColor"><path d="M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z"/></svg>
        {/if}
      </button>
    </div>
  </div>
</div>

<style>
  .vp {
    position: relative;
    width: 100%;
    height: 100%;
    background: #000;
    overflow: hidden;
    cursor: pointer;
    outline: none;
    display: block;
    border-radius: inherit;
  }

  .vp:focus-visible {
    outline: 2px solid var(--primary, #00d1b4);
    outline-offset: 2px;
  }

  .vp.fs {
    width: 100vw;
    height: 100vh;
    border-radius: 0;
  }

  video {
    width: 100%;
    height: 100%;
    object-fit: contain;
    display: block;
  }

  /* ─── Spinner ─── */
  .vp-spinner-wrap {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    pointer-events: none;
  }

  .vp-spinner {
    width: 40px;
    height: 40px;
    border: 3px solid rgba(255,255,255,0.18);
    border-top-color: rgba(255,255,255,0.85);
    border-radius: 50%;
    animation: vp-spin 0.75s linear infinite;
  }

  @keyframes vp-spin { to { transform: rotate(360deg); } }

  /* ─── Center pulse ─── */
  .vp-center-pulse {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 66px;
    height: 66px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.52);
    backdrop-filter: blur(4px);
    -webkit-backdrop-filter: blur(4px);
    display: flex;
    align-items: center;
    justify-content: center;
    animation: vp-pulse 0.55s cubic-bezier(0.22, 0.61, 0.36, 1) forwards;
    pointer-events: none;
  }

  @keyframes vp-pulse {
    0%   { opacity: 0; transform: translate(-50%, -50%) scale(0.55); }
    35%  { opacity: 1; transform: translate(-50%, -50%) scale(1.06); }
    100% { opacity: 0; transform: translate(-50%, -50%) scale(1.25); }
  }

  /* ─── Big play / replay button ─── */
  .vp-big-play {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 62px;
    height: 62px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.55);
    border: 2px solid rgba(255, 255, 255, 0.65);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.2s, transform 0.2s, border-color 0.2s, box-shadow 0.2s;
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
    cursor: pointer;
  }

  .vp-big-play:hover {
    background: rgba(0, 0, 0, 0.75);
    border-color: rgba(255, 255, 255, 0.95);
    transform: translate(-50%, -50%) scale(1.09);
    box-shadow: 0 0 0 6px rgba(255,255,255,0.08);
  }

  /* ─── Controls overlay ─── */
  .vp-controls {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    /* taller gradient for richer look */
    background: linear-gradient(
      to top,
      rgba(0,0,0,0.88) 0%,
      rgba(0,0,0,0.55) 45%,
      rgba(0,0,0,0.18) 75%,
      transparent 100%
    );
    padding: 40px 14px 10px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    opacity: 0;
    transition: opacity 0.22s ease;
    pointer-events: none;
  }

  .vp.controls-visible .vp-controls {
    opacity: 1;
    pointer-events: all;
  }

  /* ─── Progress bar ─── */
  .vp-progress {
    position: relative;
    width: 100%;
    padding: 8px 0;
    cursor: pointer;
    flex-shrink: 0;
  }

  .vp-track {
    position: relative;
    height: 3px;
    background: rgba(255, 255, 255, 0.22);
    border-radius: 999px;
    transition: height 0.14s ease;
  }

  .vp-progress:hover .vp-track {
    height: 5px;
  }

  .vp-buffered {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: rgba(255, 255, 255, 0.32);
    border-radius: 999px;
    pointer-events: none;
    transition: width 0.1s linear;
  }

  .vp-filled {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: linear-gradient(90deg, var(--primary, #00d1b4), color-mix(in srgb, var(--primary, #00d1b4) 80%, white));
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    pointer-events: none;
  }

  .vp-thumb {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 5px rgba(0,0,0,0.55);
    transform: translateX(50%) scale(0);
    transition: transform 0.14s ease;
    flex-shrink: 0;
  }

  .vp-progress:hover .vp-thumb {
    transform: translateX(50%) scale(1);
  }

  /* Hover time tooltip */
  .vp-hover-time {
    position: absolute;
    bottom: calc(100% + 4px);
    transform: translateX(-50%);
    background: rgba(0, 0, 0, 0.82);
    color: #fff;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.04em;
    padding: 3px 8px;
    border-radius: 5px;
    pointer-events: none;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    box-shadow: 0 2px 8px rgba(0,0,0,0.4);
  }

  /* ─── Bottom bar ─── */
  .vp-bar {
    display: flex;
    align-items: center;
    gap: 2px;
    min-height: 36px;
  }

  .vp-spacer { flex: 1; }

  /* ─── Buttons ─── */
  .vp-btn {
    width: 34px;
    height: 34px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    background: transparent;
    color: rgba(255,255,255,0.88);
    border-radius: 7px;
    cursor: pointer;
    transition: background 0.14s, color 0.14s, transform 0.12s;
    flex-shrink: 0;
  }

  .vp-btn:hover {
    background: rgba(255, 255, 255, 0.14);
    color: #fff;
    transform: scale(1.08);
  }

  .vp-btn:active {
    transform: scale(0.94);
  }

  .vp-btn-skip {
    opacity: 0.78;
  }

  .vp-btn-skip:hover {
    opacity: 1;
  }

  /* ─── Time ─── */
  .vp-time {
    font-size: 11.5px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.92);
    letter-spacing: 0.03em;
    white-space: nowrap;
    padding: 0 6px;
    font-variant-numeric: tabular-nums;
    user-select: none;
  }

  .vp-time-sep {
    color: rgba(255, 255, 255, 0.38);
    margin: 0 3px;
  }

  /* ─── Volume ─── */
  .vp-vol-wrap {
    display: flex;
    align-items: center;
    gap: 2px;
  }

  .vp-vol-slider {
    width: 72px;
    padding: 8px 0;
    cursor: pointer;
  }

  .vp-vol-track {
    position: relative;
    height: 3px;
    background: rgba(255,255,255,0.22);
    border-radius: 999px;
    transition: height 0.14s;
  }

  .vp-vol-wrap:hover .vp-vol-track {
    height: 4px;
  }

  .vp-vol-filled {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: linear-gradient(90deg, var(--primary, #00d1b4), color-mix(in srgb, var(--primary, #00d1b4) 80%, white));
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
  }

  .vp-vol-thumb {
    width: 11px;
    height: 11px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 4px rgba(0,0,0,0.45);
    transform: translateX(50%);
    flex-shrink: 0;
  }
</style>
