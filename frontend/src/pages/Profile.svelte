<script>
  import { api } from "../api";
  import { onMount } from "svelte";

  let user = null;

  async function load() {
    const res = await api("/me");
    user = res;
  }

  async function logout() {
    await api("/logout");
    user = null;
  }

  onMount(load);
</script>

<h2>Profile</h2>

{#if user}
  <p><b>Email:</b> {user.email}</p>
  <p><b>Name:</b> {user.firstName} {user.lastName}</p>
  <button on:click={logout}>Logout</button>
{:else}
  <p>Not logged in</p>
{/if}
