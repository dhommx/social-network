<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  export let groupId;

  let group = null;
  let members = [];
  let myRole = "";
  let userId = 0;
  let messages = [];
  let newMessage = "";
  let ws = null;
  let chatBox;

  // Invite
  let showInvite = false;
  let allUsers = [];
  let memberIds = new Set();

  // Emoji picker
  let showEmoji = false;
  const emojis = ["😀","😂","😍","🥳","😎","🤔","👍","❤️","🔥","🎉","😢","😡","🙏","💪","✨","🌟","💯","🤣","😊","🥰","😋","🤩","😭","🫡","👀","💀","🗿"];

  async function loadGroup() {
    try {
      const data = await api(`/group-detail?id=${groupId}`);
      group = data.group;
      members = data.members || [];
      myRole = data.myRole;
      userId = data.userId;
      memberIds = new Set(members.filter(m => m.status === "accepted").map(m => m.id));
    } catch (e) {
      console.error(e);
    }
  }

  async function loadMessages() {
    try {
      messages = await api(`/group-messages?groupId=${groupId}`);
      if (!Array.isArray(messages)) messages = [];
      scrollToBottom();
    } catch (e) {
      console.error(e);
      messages = [];
    }
  }

  function connectWS() {
    ws = new WebSocket("ws://localhost:8080/ws");

    ws.onopen = () => {
      console.log("WebSocket connected");
    };

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      if (data.type === "group_message" && data.groupId === groupId) {
        messages = [...messages, data];
        scrollToBottom();
      }
    };

    ws.onclose = () => {
      console.log("WebSocket disconnected, reconnecting...");
      setTimeout(connectWS, 2000);
    };

    ws.onerror = (err) => {
      console.error("WebSocket error:", err);
    };
  }

  function sendMessage() {
    if (!newMessage.trim() || !ws || ws.readyState !== WebSocket.OPEN) return;

    ws.send(JSON.stringify({
      type: "group_message",
      groupId: groupId,
      content: newMessage,
    }));

    newMessage = "";
  }

  function addEmoji(emoji) {
    newMessage += emoji;
    showEmoji = false;
  }

  function scrollToBottom() {
    setTimeout(() => {
      if (chatBox) chatBox.scrollTop = chatBox.scrollHeight;
    }, 50);
  }

  function handleKeydown(e) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  }

  // Invite logic
  async function loadAllUsers() {
    try {
      allUsers = await api("/users");
      if (!Array.isArray(allUsers)) allUsers = [];
    } catch (e) {
      allUsers = [];
    }
  }

  async function inviteUser(targetId) {
    try {
      await api("/group-invite", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, targetId }),
      });
      loadGroup();
    } catch (e) {
      alert(e.message);
    }
  }

  // Accept/decline join requests (creator only)
  async function respondRequest(targetId, action) {
    try {
      await api("/group-respond", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, targetId, action }),
      });
      loadGroup();
    } catch (e) {
      alert(e.message);
    }
  }

  async function leaveGroup() {
    try {
      await api("/group-leave", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId }),
      });
      dispatch("back");
    } catch (e) {
      alert(e.message);
    }
  }

  onMount(async () => {
    await loadGroup();
    await loadMessages();
    connectWS();
  });

  onDestroy(() => {
    if (ws) ws.close();
  });
</script>

{#if group}
<div class="group-detail">
  <div class="group-header">
    <div>
      <h2>{group.title}</h2>
      {#if group.description}
        <p class="desc">{group.description}</p>
      {/if}
    </div>
    <div class="header-actions">
      {#if myRole === "creator" || myRole === "member"}
        <button on:click={() => { showInvite = !showInvite; if(showInvite) loadAllUsers(); }} class="btn secondary small">
          {showInvite ? "Close" : "Invite"}
        </button>
      {/if}
      {#if myRole === "member"}
        <button on:click={leaveGroup} class="btn danger small">Leave</button>
      {/if}
      <button on:click={() => dispatch("back")} class="btn secondary small">Back</button>
    </div>
  </div>

  <!-- Invite Panel -->
  {#if showInvite}
    <div class="invite-panel">
      <h4>Invite Users</h4>
      <div class="invite-list">
        {#each allUsers.filter(u => !memberIds.has(u.id) && !members.some(m => m.id === u.id)) as user}
          <div class="invite-item">
            <span>{user.firstName} {user.lastName}</span>
            <button on:click={() => inviteUser(user.id)} class="btn primary small">Invite</button>
          </div>
        {:else}
          <p class="empty-small">No users to invite.</p>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Members & Requests -->
  <div class="members-section">
    <h4>Members ({members.filter(m => m.status === "accepted").length})</h4>
    <div class="members-list">
      {#each members.filter(m => m.status === "accepted") as member}
        <span class="member-chip">
          {member.name}
          {#if member.role === "creator"}
            <small class="role-badge">👑</small>
          {/if}
        </span>
      {/each}
    </div>

    <!-- Pending requests (creator only) -->
    {#if myRole === "creator"}
      {#each members.filter(m => m.status === "pending") as pending}
        <div class="pending-item">
          <span>{pending.name} wants to join</span>
          <button on:click={() => respondRequest(pending.id, "accept")} class="btn primary small">Accept</button>
          <button on:click={() => respondRequest(pending.id, "decline")} class="btn secondary small">Decline</button>
        </div>
      {/each}
    {/if}
  </div>

  <!-- Chat -->
  {#if myRole === "creator" || myRole === "member"}
    <div class="chat-section">
      <h4>💬 Group Chat</h4>
      <div class="chat-box" bind:this={chatBox}>
        {#if messages.length === 0}
          <p class="empty-chat">No messages yet. Say hello! 👋</p>
        {/if}
        {#each messages as msg}
          <div class="message" class:own={msg.userId === userId}>
            <div class="msg-header">
              <strong class="msg-author">{msg.userName}</strong>
              <small class="msg-time">{msg.createdAt}</small>
            </div>
            <div class="msg-content">{msg.content}</div>
          </div>
        {/each}
      </div>
      <div class="chat-input">
        <div class="input-row">
          <button on:click={() => (showEmoji = !showEmoji)} class="emoji-btn">😊</button>
          <input
            bind:value={newMessage}
            on:keydown={handleKeydown}
            placeholder="Type a message..."
            class="msg-input"
          />
          <button on:click={sendMessage} class="btn primary small">Send</button>
        </div>
        {#if showEmoji}
          <div class="emoji-picker">
            {#each emojis as emoji}
              <button on:click={() => addEmoji(emoji)} class="emoji-item">{emoji}</button>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  {/if}
</div>
{:else}
  <p>Loading group...</p>
{/if}

<style>
  .group-detail {
    width: 100%;
  }

  .group-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 20px;
    flex-wrap: wrap;
    gap: 10px;
  }

  .group-header h2 {
    margin: 0;
    color: #333;
  }

  .desc {
    color: #666;
    margin: 4px 0 0 0;
    font-size: 0.9rem;
  }

  .header-actions {
    display: flex;
    gap: 8px;
  }

  /* Invite */
  .invite-panel {
    background: #f8f9fa;
    border-radius: 10px;
    padding: 15px;
    margin-bottom: 15px;
  }

  .invite-panel h4 {
    margin: 0 0 10px 0;
  }

  .invite-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 200px;
    overflow-y: auto;
  }

  .invite-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 6px 10px;
    background: white;
    border-radius: 6px;
  }

  /* Members */
  .members-section {
    margin-bottom: 20px;
  }

  .members-section h4 {
    margin: 0 0 10px 0;
    color: #333;
  }

  .members-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 10px;
  }

  .member-chip {
    background: #e8ecf1;
    padding: 4px 12px;
    border-radius: 16px;
    font-size: 0.85rem;
  }

  .role-badge {
    margin-left: 2px;
  }

  .pending-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    background: #fff3cd;
    border-radius: 8px;
    margin-bottom: 6px;
    font-size: 0.9rem;
  }

  /* Chat */
  .chat-section {
    border-top: 1px solid #e1e5e9;
    padding-top: 15px;
  }

  .chat-section h4 {
    margin: 0 0 10px 0;
  }

  .chat-box {
    background: #f0f2f5;
    border-radius: 12px;
    padding: 15px;
    height: 350px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-bottom: 12px;
  }

  .empty-chat {
    text-align: center;
    color: #999;
    padding: 40px 0;
  }

  .message {
    max-width: 75%;
    padding: 8px 14px;
    border-radius: 12px;
    background: white;
    box-shadow: 0 1px 2px rgba(0,0,0,0.08);
    align-self: flex-start;
  }

  .message.own {
    background: #667eea;
    color: white;
    align-self: flex-end;
  }

  .msg-header {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 2px;
  }

  .msg-author {
    font-size: 0.8rem;
  }

  .message.own .msg-author {
    color: rgba(255,255,255,0.8);
  }

  .msg-time {
    font-size: 0.7rem;
    color: #999;
  }

  .message.own .msg-time {
    color: rgba(255,255,255,0.6);
  }

  .msg-content {
    font-size: 0.95rem;
    word-wrap: break-word;
  }

  .chat-input {
    position: relative;
  }

  .input-row {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .emoji-btn {
    background: none;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    padding: 8px 12px;
    font-size: 1.2rem;
    cursor: pointer;
    transition: border-color 0.2s;
  }

  .emoji-btn:hover {
    border-color: #667eea;
  }

  .msg-input {
    flex: 1;
    padding: 10px 14px;
    border: 2px solid #e1e5e9;
    border-radius: 8px;
    font-size: 15px;
    font-family: inherit;
  }

  .msg-input:focus {
    outline: none;
    border-color: #667eea;
  }

  .emoji-picker {
    position: absolute;
    bottom: 50px;
    left: 0;
    background: white;
    border: 1px solid #e1e5e9;
    border-radius: 12px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    max-width: 280px;
    box-shadow: 0 4px 16px rgba(0,0,0,0.15);
    z-index: 10;
  }

  .emoji-item {
    background: none;
    border: none;
    font-size: 1.4rem;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    transition: background 0.2s;
  }

  .emoji-item:hover {
    background: #f0f0f0;
  }

  .empty-small {
    color: #999;
    font-size: 0.85rem;
    margin: 0;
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

  .danger {
    background: #dc3545;
    color: white;
  }

  .danger:hover {
    background: #c82333;
  }

  .small {
    padding: 6px 14px;
    font-size: 13px;
  }
</style>
