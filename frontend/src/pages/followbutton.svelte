<script>
  import { api } from "../api";
  export let targetId;
  let following = false;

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