<script>
  import { onMount, createEventDispatcher } from "svelte";
  import { api } from "../api";
  import Followbutton from "./followbutton.svelte";

  const dispatch = createEventDispatcher();

  let users = [];

  async function load() {
    try {
      users = await api("/users");
    } catch (e) {
      if (e.message && e.message.toLowerCase().includes("unauthorized")) {
        dispatch("logout");
      } else {
        console.error("failed to load users", e);
      }
    }
  }

  onMount(load);


</script>

<h2>👥 Discover Users</h2>
<button on:click={() => dispatch('back')} style="margin-bottom: 20px;">← Back to Feed</button>

{#each users as u}
  <div class="user">
    {#if u.avatar}
      <!-- svelte-ignore -->
      <img src={`http://localhost:8080/${u.avatar}`} />
    {/if}

    <div class="info">
      <h3>{u.firstName} {u.lastName}</h3>
      <Followbutton targetId={u.id} />
    </div>
  </div>
{/each}

<style>
.user {
  display: flex;
  align-items: center;
  gap: 15px;
  background: white;
  padding: 15px;
  margin: 10px 0;
  border-radius: 10px;
  box-shadow: 0 3px 10px rgba(0,0,0,0.1);
}

img {
  width: 60px;
  height: 60px;
  border-radius: 50%;
}

.info {
  flex: 1;
}
</style>