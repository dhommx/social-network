<script>
  import { api } from "../api";
  import { onMount } from "svelte";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  let groups = [];
  let showCreate = false;
  let newTitle = "";
  let newDescription = "";

  async function loadGroups() {
    try {
      groups = await api("/groups");
      if (!Array.isArray(groups)) groups = [];
    } catch (e) {
      console.error(e);
      groups = [];
    }
  }

  async function createGroup() {
    if (!newTitle.trim()) return;
    try {
      await api("/groups", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: newTitle, description: newDescription }),
      });
      newTitle = "";
      newDescription = "";
      showCreate = false;
      loadGroups();
    } catch (e) {
      alert(e.message);
    }
  }

  async function requestJoin(groupId) {
    try {
      await api("/group-join", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId }),
      });
      loadGroups();
    } catch (e) {
      alert(e.message);
    }
  }

  async function respondInvite(groupId, action) {
    try {
      const me = await api("/me");
      await api("/group-respond", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, targetId: me.id, action }),
      });
      loadGroups();
    } catch (e) {
      alert(e.message);
    }
  }

  function openGroup(groupId) {
    dispatch("openGroup", groupId);
  }

  onMount(loadGroups);
</script>

<div class="groups-page">
  <div class="header">
    <h2>Groups</h2>
    <div class="header-buttons">
      <button on:click={() => (showCreate = !showCreate)} class="btn primary">
        {showCreate ? "Cancel" : "+ New Group"}
      </button>
      <button on:click={() => dispatch("back")} class="btn secondary">Back to Feed</button>
    </div>
  </div>

  {#if showCreate}
    <div class="create-form">
      <input bind:value={newTitle} placeholder="Group title" class="input" />
      <textarea bind:value={newDescription} placeholder="Description (optional)" class="textarea"></textarea>
      <button on:click={createGroup} class="btn primary">Create Group</button>
    </div>
  {/if}

  <div class="groups-list">
    {#if groups.length === 0}
      <p class="empty">No groups yet. Create the first one!</p>
    {/if}
    {#each groups as group}
      <div class="group-card">
        <div class="group-info">
          <h3>{group.title}</h3>
          {#if group.description}
            <p class="desc">{group.description}</p>
          {/if}
          <small class="meta">Created by {group.creatorName} · {group.memberCount} members</small>
        </div>
        <div class="group-actions">
          {#if group.myRole === "creator" || group.myRole === "member"}
            <button on:click={() => openGroup(group.id)} class="btn primary small">Open</button>
          {:else if group.myRole === "pending"}
            <span class="badge pending">Request Pending</span>
          {:else if group.myRole === "invited"}
            <button on:click={() => respondInvite(group.id, "accept")} class="btn primary small">Accept</button>
            <button on:click={() => respondInvite(group.id, "decline")} class="btn secondary small">Decline</button>
          {:else}
            <button on:click={() => requestJoin(group.id)} class="btn primary small">Request Join</button>
          {/if}
        </div>
      </div>
    {/each}
  </div>
</div>

<style>
  .groups-page {
    width: 100%;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 25px;
    flex-wrap: wrap;
    gap: 10px;
  }

  .header h2 {
    margin: 0;
    color: #333;
    font-size: 1.8rem;
  }

  .header-buttons {
    display: flex;
    gap: 10px;
  }

  .create-form {
    background: #f8f9fa;
    padding: 20px;
    border-radius: 12px;
    margin-bottom: 25px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .input {
    padding: 12px;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    font-size: 16px;
  }

  .input:focus {
    outline: none;
    border-color: #667eea;
  }

  .textarea {
    padding: 12px;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    font-size: 14px;
    resize: vertical;
    min-height: 60px;
    font-family: inherit;
  }

  .textarea:focus {
    outline: none;
    border-color: #667eea;
  }

  .groups-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .group-card {
    background: white;
    border: 1px solid #e1e5e9;
    border-radius: 12px;
    padding: 18px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
    transition: box-shadow 0.3s ease;
  }

  .group-card:hover {
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  }

  .group-info h3 {
    margin: 0 0 4px 0;
    color: #333;
  }

  .desc {
    margin: 0 0 6px 0;
    color: #666;
    font-size: 0.9rem;
  }

  .meta {
    color: #999;
    font-size: 0.8rem;
  }

  .group-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .badge {
    padding: 6px 14px;
    border-radius: 20px;
    font-size: 0.8rem;
    font-weight: 600;
  }

  .badge.pending {
    background: #fff3cd;
    color: #856404;
  }

  .empty {
    text-align: center;
    color: #999;
    padding: 40px 0;
  }

  .btn {
    padding: 10px 18px;
    border: none;
    border-radius: 8px;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s ease;
    font-weight: 600;
  }

  .primary {
    background: #667eea;
    color: white;
  }

  .primary:hover {
    background: #5a6fd8;
  }

  .secondary {
    background: #6c757d;
    color: white;
  }

  .secondary:hover {
    background: #5a6268;
  }

  .small {
    padding: 6px 14px;
    font-size: 13px;
  }
</style>
