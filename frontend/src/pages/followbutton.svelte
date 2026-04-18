<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { onWS } from "../ws.js";

  export let targetId;
  export let isFollowing = false;
  let status = isFollowing ? "following" : "none";
  let unsubWS;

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

    unsubWS = onWS("followbtn-" + targetId, (msg) => {
      if (msg.type === "follow_accepted" && msg.byUserId === targetId) {
        status = "following";
      }
    });
  });

  onDestroy(() => {
    if (unsubWS) unsubWS();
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
  padding: 7px 16px;
  background: #0F141B;
  color: #90abc4;
  border: 1px solid rgba(255,255,255,0.06);
    border-radius: 999px;
  font-size: 12px;
    font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
    cursor: not-allowed;
    width: auto;
  }

  .btn-requested:hover {
    transform: none;
  }
  
  .btn-follow {
    padding: 7px 16px;
    background: rgba(59, 130, 246, 0.16);
    color: var(--text);
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    transition: background 0.2s;
    width: auto;
  }

  .btn-follow:hover {
    background: rgba(59, 130, 246, 0.24);
  }

  .btn-unfollow {
    padding: 7px 16px;
    background: #0F141B;
    color: #9fb8cf;
    border: 1px solid rgba(255,255,255,0.06);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    transition: all 0.2s;
    width: auto;
  }

  .btn-unfollow:hover {
    border-color: rgba(255, 95, 103, 0.5);
    color: #ffafb4;
    background: rgba(255, 95, 103, 0.12);
  }
</style>
