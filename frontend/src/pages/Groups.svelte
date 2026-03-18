<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  let groups = [];
  let showCreate = false;
  let newTitle = "";
  let newDescription = "";
  let ws = null;
  let destroyed = false;

  function connectWS() {
    ws = new WebSocket("ws://localhost:8080/ws");
    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      if (data.type === "group_membership_update") {
        loadGroups();
      }
    };
    ws.onclose = () => {
      if (!destroyed) setTimeout(connectWS, 2000);
    };
  }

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

  onMount(() => {
    loadGroups();
    connectWS();
  });

  onDestroy(() => {
    destroyed = true;
    if (ws) {
      ws.onclose = null;
      ws.close();
    }
  });
</script>

<div class="page">
  <div class="page-header">
    <div>
      <h2>Groups</h2>
      <p class="subtitle">Join communities that interest you</p>
    </div>
    <button on:click={() => (showCreate = !showCreate)} class="btn-new">
      {showCreate ? "Cancel" : "+ New Group"}
    </button>
  </div>

  {#if showCreate}
    <div class="create-card">
      <h3 class="create-title">Create a Group</h3>
      <input bind:value={newTitle} placeholder="Group name" class="field" />
      <textarea bind:value={newDescription} placeholder="Description (optional)" class="field textarea" rows="3"></textarea>
      <button on:click={createGroup} class="btn-create">Create Group</button>
    </div>
  {/if}

  <div class="groups-list">
    {#if groups.length === 0}
      <div class="empty">
        <div class="empty-icon">👥</div>
        <p>No groups yet. Create the first one!</p>
      </div>
    {:else}
      {#each groups as group}
        <div class="group-card">
          <div class="group-icon">
            {group.title.charAt(0).toUpperCase()}
          </div>
          <div class="group-info">
            <h3 class="group-title">{group.title}</h3>
            {#if group.description}
              <p class="group-desc">{group.description}</p>
            {/if}
            <span class="group-meta">
              By {group.creatorName} · {group.memberCount} {group.memberCount === 1 ? "member" : "members"}
            </span>
          </div>
          <div class="group-actions">
            {#if group.myRole === "creator" || group.myRole === "member"}
              <button on:click={() => openGroup(group.id)} class="btn-open">Open</button>
            {:else if group.myRole === "pending"}
              <span class="badge-pending">Pending</span>
            {:else if group.myRole === "invited"}
              <button on:click={() => respondInvite(group.id, "accept")} class="btn-accept">Accept</button>
              <button on:click={() => respondInvite(group.id, "decline")} class="btn-decline">Decline</button>
            {:else}
              <button on:click={() => requestJoin(group.id)} class="btn-join">Join</button>
            {/if}
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .page { width: 100%; }

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 20px;
    gap: 12px;
  }

  .page-header h2 {
    font-size: 1.4rem;
    font-weight: 800;
    color: #0f1419;
    margin: 0 0 4px 0;
  }

  .subtitle {
    color: #536471;
    font-size: 14px;
    margin: 0;
  }

  .btn-new {
    padding: 8px 20px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    white-space: nowrap;
    width: auto;
    flex-shrink: 0;
  }

  .btn-new:hover { background: #1a8cd8; transform: none; }

  .create-card {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 20px;
    margin-bottom: 16px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .create-title {
    font-size: 1rem;
    font-weight: 700;
    color: #0f1419;
    margin: 0;
  }

  .field {
    width: 100%;
    padding: 12px 16px;
    border: 1.5px solid #e7ecf0;
    border-radius: 8px;
    font-size: 15px;
    font-family: inherit;
    background: #f7f9fa;
    color: #0f1419;
    transition: all 0.2s;
    box-sizing: border-box;
    margin: 0;
  }

  .field:focus {
    outline: none;
    border-color: #1d9bf0;
    background: white;
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
  }

  .textarea { resize: vertical; min-height: 80px; }

  .btn-create {
    align-self: flex-end;
    padding: 9px 24px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
  }

  .btn-create:hover { background: #1a8cd8; transform: none; }

  .groups-list { display: flex; flex-direction: column; gap: 10px; }

  .group-card {
    display: flex;
    align-items: center;
    gap: 14px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    transition: box-shadow 0.15s;
  }

  .group-card:hover { box-shadow: 0 2px 10px rgba(0,0,0,0.06); }

  .group-icon {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.3rem;
    font-weight: 700;
    flex-shrink: 0;
  }

  .group-info { flex: 1; min-width: 0; }

  .group-title {
    font-size: 15px;
    font-weight: 700;
    color: #0f1419;
    margin: 0 0 3px 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .group-desc {
    font-size: 13px;
    color: #536471;
    margin: 0 0 4px 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .group-meta { font-size: 12px; color: #aab8c2; }

  .group-actions { display: flex; gap: 6px; flex-shrink: 0; }

  .btn-open {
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

  .btn-open:hover { background: #1a8cd8; transform: none; }

  .btn-join {
    padding: 7px 18px;
    border: 1.5px solid #1d9bf0;
    background: none;
    color: #1d9bf0;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
  }

  .btn-join:hover { background: #e8f5fd; transform: none; }

  .btn-accept {
    padding: 7px 14px;
    background: #00ba7c;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    width: auto;
  }

  .btn-accept:hover { background: #009e6a; transform: none; }

  .btn-decline {
    padding: 7px 14px;
    border: 1.5px solid #e7ecf0;
    background: none;
    color: #536471;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    width: auto;
  }

  .btn-decline:hover { border-color: #f4212e; color: #f4212e; transform: none; }

  .badge-pending {
    padding: 6px 14px;
    background: #fff8e6;
    color: #b45309;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    border: 1px solid #fde68a;
  }

  .empty {
    text-align: center;
    padding: 60px 20px;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
  }

  .empty-icon { font-size: 2.5rem; margin-bottom: 12px; }

  .empty p { margin: 0; font-size: 15px; color: #536471; }
</style>
