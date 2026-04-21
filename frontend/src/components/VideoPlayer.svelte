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
  let bufferedEnd = 0;
  let volume = 1;
  let muted = false;
  let fullscreen = false;
  let showControls = true;
  let showVolume = false;
  let showCenterPulse = false;

  // Seeking
  let seeking = false;
  let progressEl;

  // Volume drag
  let volumeDragging = false;
  let volumeEl;

  let hideTimer;

  // ─── Helpers ───────────────────────────────────────────────
  function fmt(s) {
    if (!isFinite(s) || isNaN(s)) return "0:00";
    const m = Math.floor(s / 60);
    const sec = Math.floor(s % 60);
    return `${m}:${sec.toString().padStart(2, "0")}`;
  }

  function progressPct() {
    return duration > 0 ? (currentTime / duration) * 100 : 0;
  }

  function bufferedPct() {
    return duration > 0 ? (bufferedEnd / duration) * 100 : 0;
  }

  // ─── Controls visibility ───────────────────────────────────
  function bumpControls() {
    showControls = true;
    clearTimeout(hideTimer);
    if (playing) {
      hideTimer = setTimeout(() => { showControls = false; }, 2800);
    }
  }

  function onMouseLeave() {
    if (playing) {
      clearTimeout(hideTimer);
      hideTimer = setTimeout(() => { showControls = false; }, 800);
    }
  }

  // ─── Playback ──────────────────────────────────────────────
  function togglePlay() {
    if (!video) return;
    playing ? video.pause() : video.play();
    flashCenterPulse();
  }

  function flashCenterPulse() {
    showCenterPulse = true;
    setTimeout(() => { showCenterPulse = false; }, 500);
  }

  // ─── Progress bar ──────────────────────────────────────────
  function seekTo(e) {
    if (!progressEl || !duration) return;
    const rect = progressEl.getBoundingClientRect();
    const pct = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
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

  // ─── Volume ────────────────────────────────────────────────
  function setVolumeFromEl(e) {
    if (!volumeEl) return;
    const rect = volumeEl.getBoundingClientRect();
    const pct = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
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

  // ─── Keyboard ──────────────────────────────────────────────
  function onKeyDown(e) {
    if (!container?.contains(document.activeElement) && document.activeElement !== container) return;
    switch (e.key) {
      case " ": case "k": e.preventDefault(); togglePlay(); break;
      case "f": e.preventDefault(); toggleFullscreen(); break;
      case "m": e.preventDefault(); toggleMute(); break;
      case "ArrowRight": e.preventDefault(); if (video) video.currentTime = Math.min(duration, currentTime + 5); break;
      case "ArrowLeft":  e.preventDefault(); if (video) video.currentTime = Math.max(0, currentTime - 5); break;
      case "ArrowUp":    e.preventDefault(); volume = Math.min(1, volume + 0.1); if (video) { video.volume = volume; muted = false; } break;
      case "ArrowDown":  e.preventDefault(); volume = Math.max(0, volume - 0.1); if (video) video.volume = volume; break;
    }
  }

  // ─── Video events ──────────────────────────────────────────
  function onTimeUpdate() {
    currentTime = video.currentTime;
    if (video.buffered.length > 0) {
      bufferedEnd = video.buffered.end(video.buffered.length - 1);
    }
  }

  function onDurationChange() { duration = video.duration; }
  function onPlay()    { playing = true; bumpControls(); }
  function onPause()   { playing = false; showControls = true; clearTimeout(hideTimer); }
  function onEnded()   { playing = false; showControls = true; clearTimeout(hideTimer); currentTime = 0; }
  function onWaiting() { buffering = true; }
  function onCanPlay() { buffering = false; loading = false; }
  function onLoaded()  { loading = false; }

  onMount(() => {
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
    on:timeupdate={onTimeUpdate}
    on:durationchange={onDurationChange}
    on:play={onPlay}
    on:pause={onPause}
    on:ended={onEnded}
    on:waiting={onWaiting}
    on:canplay={onCanPlay}
    on:loadeddata={onLoaded}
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
      {#if playing}
        <svg viewBox="0 0 24 24" width="28" height="28" fill="white"><path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/></svg>
      {:else}
        <svg viewBox="0 0 24 24" width="28" height="28" fill="white"><path d="M8 5v14l11-7z"/></svg>
      {/if}
    </div>
  {/if}

  <!-- Big play button when paused and not loading -->
  {#if !playing && !loading && currentTime === 0}
    <button class="vp-big-play" on:click={togglePlay} aria-label="Play">
      <svg viewBox="0 0 24 24" width="30" height="30" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
    </button>
  {/if}

  <!-- Controls overlay -->
  <div class="vp-controls">
    <!-- Progress bar -->
    <div
      class="vp-progress"
      bind:this={progressEl}
      on:mousedown={onProgressDown}
      role="slider"
      aria-label="Seek"
      aria-valuemin="0"
      aria-valuemax={duration}
      aria-valuenow={currentTime}
      tabindex="-1"
    >
      <div class="vp-track">
        <div class="vp-buffered" style="width: {bufferedPct()}%"></div>
        <div class="vp-filled" style="width: {progressPct()}%">
          <div class="vp-thumb"></div>
        </div>
      </div>
    </div>

    <!-- Bottom bar -->
    <div class="vp-bar">
      <!-- Play / Pause -->
      <button class="vp-btn" on:click={togglePlay} aria-label={playing ? "Pause" : "Play"}>
        {#if playing}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/></svg>
        {:else}
          <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
        {/if}
      </button>

      <!-- Time -->
      <span class="vp-time">{fmt(currentTime)} <span class="vp-time-sep">/</span> {fmt(duration)}</span>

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
  }

  .vp.fs {
    width: 100vw;
    height: 100vh;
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
    width: 36px;
    height: 36px;
    border: 3px solid rgba(255,255,255,0.2);
    border-top-color: #fff;
    border-radius: 50%;
    animation: vp-spin 0.7s linear infinite;
  }

  @keyframes vp-spin { to { transform: rotate(360deg); } }

  /* ─── Center pulse ─── */
  .vp-center-pulse {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 60px;
    height: 60px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.55);
    display: flex;
    align-items: center;
    justify-content: center;
    animation: vp-pulse 0.5s ease forwards;
    pointer-events: none;
  }

  @keyframes vp-pulse {
    0%   { opacity: 0; transform: translate(-50%, -50%) scale(0.6); }
    40%  { opacity: 1; transform: translate(-50%, -50%) scale(1.05); }
    100% { opacity: 0; transform: translate(-50%, -50%) scale(1.2); }
  }

  /* ─── Big play button ─── */
  .vp-big-play {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 64px;
    height: 64px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.6);
    border: 2px solid rgba(255, 255, 255, 0.7);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.2s, transform 0.2s, border-color 0.2s;
    backdrop-filter: blur(6px);
    -webkit-backdrop-filter: blur(6px);
    cursor: pointer;
  }

  .vp-big-play:hover {
    background: rgba(0, 0, 0, 0.8);
    border-color: #fff;
    transform: translate(-50%, -50%) scale(1.08);
  }

  /* ─── Controls overlay ─── */
  .vp-controls {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    background: linear-gradient(to top, rgba(0,0,0,0.85) 0%, rgba(0,0,0,0.4) 60%, transparent 100%);
    padding: 32px 12px 10px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    opacity: 0;
    transition: opacity 0.25s ease;
    pointer-events: none;
  }

  .vp.controls-visible .vp-controls {
    opacity: 1;
    pointer-events: all;
  }

  /* ─── Progress bar ─── */
  .vp-progress {
    width: 100%;
    padding: 6px 0;
    cursor: pointer;
    flex-shrink: 0;
  }

  .vp-track {
    position: relative;
    height: 3px;
    background: rgba(255, 255, 255, 0.2);
    border-radius: 999px;
    transition: height 0.15s;
  }

  .vp-progress:hover .vp-track {
    height: 5px;
  }

  .vp-buffered {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: rgba(255, 255, 255, 0.3);
    border-radius: 999px;
    pointer-events: none;
  }

  .vp-filled {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: var(--primary, #00d1b4);
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
  }

  .vp-thumb {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 0 4px rgba(0,0,0,0.5);
    transform: translateX(50%) scale(0);
    transition: transform 0.15s;
    flex-shrink: 0;
  }

  .vp-progress:hover .vp-thumb {
    transform: translateX(50%) scale(1);
  }

  /* ─── Bottom bar ─── */
  .vp-bar {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .vp-spacer { flex: 1; }

  /* ─── Buttons ─── */
  .vp-btn {
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    background: transparent;
    color: rgba(255,255,255,0.9);
    border-radius: 6px;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
    flex-shrink: 0;
  }

  .vp-btn:hover {
    background: rgba(255, 255, 255, 0.15);
    color: #fff;
  }

  /* ─── Time ─── */
  .vp-time {
    font-size: 11px;
    font-weight: 600;
    color: rgba(255, 255, 255, 0.9);
    letter-spacing: 0.04em;
    white-space: nowrap;
    padding: 0 4px;
    font-variant-numeric: tabular-nums;
  }

  .vp-time-sep {
    color: rgba(255, 255, 255, 0.45);
    margin: 0 2px;
  }

  /* ─── Volume ─── */
  .vp-vol-wrap {
    display: flex;
    align-items: center;
    gap: 2px;
  }

  .vp-vol-slider {
    width: 64px;
    padding: 6px 0;
    cursor: pointer;
  }

  .vp-vol-track {
    position: relative;
    height: 3px;
    background: rgba(255,255,255,0.2);
    border-radius: 999px;
  }

  .vp-vol-filled {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    background: var(--primary, #00d1b4);
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: flex-end;
  }

  .vp-vol-thumb {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 0 3px rgba(0,0,0,0.4);
    transform: translateX(50%);
    flex-shrink: 0;
  }
</style>
