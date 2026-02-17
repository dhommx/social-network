<script>
  import { api } from "../api";
  import { onMount } from "svelte";

  let user = null;

  async function load() {
    try {
      user = await api("/me");
      console.log(user)
    } catch {
      user = null;
    }
  }

  async function logout() {
    await api("/logout");
    user = null;
  }

  onMount(load);
</script>

<h2>Profile</h2>

{#if user}
  <div class="profile">
    {#if user.avatar}
  <!-- svelte-ignore a11y_missing_attribute -->
  <img src={"http://localhost:8080/" + user.avatar} width="120"/>
{/if}

    <p><strong>Email:</strong> {user.email}</p>
    <p><strong>Name:</strong> {user.firstName} {user.lastName}</p>

    <button on:click={logout}>Logout</button>
  </div>
{:else}
  <p>Not logged in</p>
{/if}

<style>
  .profile {
    margin-top: 20px;
  }
</style>
