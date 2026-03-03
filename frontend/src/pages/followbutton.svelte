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
  <button class="unfollow" on:click={unfollow}>Unfollow</button>
{:else}
  <button class="follow" on:click={follow}>Follow</button>
{/if}

<style>
.follow { background:#646cff; color:white; padding:6px 12px; }
.unfollow { background:#ccc; }
</style>