<script>
  import { api } from "../api";
  import { onMount } from "svelte";

  export let targetId;
  export let isFollowing = false;
  let status = isFollowing ? "following" : "none";

  onMount(async () => {
    try {
      const response = await api(`/follow-status?id=${targetId}`);
      if (response.isFollowing) {
        status = "following";
      } else if (response.isRequested) {
        status = "requested";
      } else {
        status = "none";
      }
    } catch (error) {
      console.error("Failed to fetch follow status:", error);
    }
  });

  $: if (isFollowing && status === "none") {
    status = "following";
  }

  async function follow() {
    const response = await api("/follow?id=" + targetId, { method: "POST" });
    if (response.isFollowing) {
      status = "following";
    } else if (response.isRequested) {
      status = "requested";
    } else {
      status = "following";
    }
  }

  async function unfollow() {
    await api("/unfollow?id=" + targetId, { method: "POST" });
    status = "none";
  }
</script>

{#if status === "following"}
  <button class="btn-unfollow" on:click={unfollow}>Following</button>
{:else if status === "requested"}
  <button class="btn-requested" disabled>Requested</button>
{:else}
  <button class="btn-follow" on:click={follow}>Follow</button>
{/if}  

<style>

.btn-requested {
    padding: 7px 18px;
    background: #e2e8f0;
    color: #475569;
    border: 1px solid #cfd9de;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: not-allowed;
    width: auto;
  }

  .btn-requested:hover {
    transform: none;
  }
  
  .btn-follow {
    padding: 7px 18px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
  }

  .btn-follow:hover {
    background: #1a8cd8;
    transform: none;
  }

  .btn-unfollow {
    padding: 7px 18px;
    background: none;
    color: #0f1419;
    border: 1.5px solid #cfd9de;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.15s;
    width: auto;
  }

  .btn-unfollow:hover {
    border-color: #f4212e;
    color: #f4212e;
    background: #fde8e8;
    transform: none;
  }
</style>
