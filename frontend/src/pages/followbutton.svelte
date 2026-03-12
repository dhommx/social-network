<script>
  import { api } from "../api";
  import { onMount } from "svelte";

  export let targetId;
  export let isFollowing = false;
  let following = isFollowing;

  onMount(async () => {
    try {
      const response = await api(`/follow-status?id=${targetId}`);
      following = response.isFollowing;
    } catch (error) {
      console.error("Failed to fetch follow status:", error);
    }
  });

  $: following = isFollowing;

  async function follow() {
    await api("/follow?id=" + targetId, { method: "POST" });
    following = true;
  }

  async function unfollow() {
    await api("/unfollow?id=" + targetId, { method: "POST" });
    following = false;
  }
</script>

{#if following}
  <button class="btn-unfollow" on:click={unfollow}>Following</button>
{:else}
  <button class="btn-follow" on:click={follow}>Follow</button>
{/if}

<style>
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
