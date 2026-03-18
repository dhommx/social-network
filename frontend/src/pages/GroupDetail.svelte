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

  // Events
  let events = [];
  let showCreateEvent = false;
  let newEvent = { title: "", description: "", eventTime: "" };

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
      } else if (data.type === "group_event" && data.groupId === groupId) {
        loadEvents();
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

  async function loadEvents() {
    try {
      events = await api(`/group-events?groupId=${groupId}`);
      if (!Array.isArray(events)) events = [];
    } catch (e) {
      events = [];
    }
  }

  async function createEvent() {
    if (!newEvent.title.trim() || !newEvent.eventTime) return;
    try {
      await api("/group-events", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, ...newEvent }),
      });
      newEvent = { title: "", description: "", eventTime: "" };
      showCreateEvent = false;
      loadEvents();
    } catch (e) {
      alert(e.message);
    }
  }

  async function respondEvent(eventId, response) {
    try {
      await api("/group-event-respond", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ eventId, response }),
      });
      loadEvents();
    } catch (e) {
      alert(e.message);
    }
  }

  onMount(async () => {
    await loadGroup();
    await loadMessages();
    await loadEvents();
    connectWS();
  });

  onDestroy(() => {
    if (ws) ws.close();
  });
</script>

{#if group}
<div class="group-detail">

  <!-- Header -->
  <div class="group-header">
    <div class="header-left">
      <div class="group-icon">{group.title.charAt(0).toUpperCase()}</div>
      <div>
        <h2 class="group-name">{group.title}</h2>
        {#if group.description}
          <p class="group-desc">{group.description}</p>
        {/if}
      </div>
    </div>
    <div class="header-actions">
      {#if myRole === "creator" || myRole === "member"}
        <button on:click={() => { showInvite = !showInvite; if(showInvite) loadAllUsers(); }} class="btn-secondary">
          {showInvite ? "Close" : "Invite"}
        </button>
      {/if}
      {#if myRole === "member"}
        <button on:click={leaveGroup} class="btn-danger">Leave</button>
      {/if}
      <button on:click={() => dispatch("back")} class="btn-ghost">← Back</button>
    </div>
  </div>

  <!-- Invite Panel -->
  {#if showInvite}
    <div class="invite-panel">
      <h4 class="panel-title">Invite People</h4>
      <div class="invite-list">
        {#each allUsers.filter(u => !memberIds.has(u.id) && !members.some(m => m.id === u.id)) as user}
          <div class="invite-item">
            <div class="invite-avatar">{user.firstName.charAt(0).toUpperCase()}</div>
            <span class="invite-name">{user.firstName} {user.lastName}</span>
            <button on:click={() => inviteUser(user.id)} class="btn-invite">Invite</button>
          </div>
        {:else}
          <p class="empty-small">No users to invite.</p>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Members -->
  <div class="members-section">
    <h4 class="section-label">Members ({members.filter(m => m.status === "accepted").length})</h4>
    <div class="members-list">
      {#each members.filter(m => m.status === "accepted") as member}
        <div class="member-chip">
          <div class="chip-avatar">{member.name.charAt(0).toUpperCase()}</div>
          <span class="chip-name">{member.name}</span>
          {#if member.role === "creator"}
            <span class="crown">👑</span>
          {/if}
        </div>
      {/each}
    </div>

    {#if myRole === "creator"}
      {#each members.filter(m => m.status === "pending") as pending}
        <div class="pending-item">
          <div class="pending-avatar">{pending.name.charAt(0).toUpperCase()}</div>
          <span class="pending-name"><strong>{pending.name}</strong> wants to join</span>
          <button on:click={() => respondRequest(pending.id, "accept")} class="btn-accept">Accept</button>
          <button on:click={() => respondRequest(pending.id, "decline")} class="btn-decline">Decline</button>
        </div>
      {/each}
    {/if}
  </div>

  <!-- Events -->
  {#if myRole === "creator" || myRole === "member"}
    <div class="events-section">
      <div class="events-header">
        <h4 class="section-label">📅 Events ({events.length})</h4>
        <button on:click={() => (showCreateEvent = !showCreateEvent)} class="btn-secondary">
          {showCreateEvent ? "Cancel" : "+ New Event"}
        </button>
      </div>

      {#if showCreateEvent}
        <div class="event-form">
          <input
            bind:value={newEvent.title}
            placeholder="Event title *"
            class="event-input"
          />
          <textarea
            bind:value={newEvent.description}
            placeholder="Description (optional)"
            class="event-textarea"
            rows="2"
          ></textarea>
          <input
            type="datetime-local"
            bind:value={newEvent.eventTime}
            class="event-input"
          />
          <button on:click={createEvent} class="btn-create-event">Create Event</button>
        </div>
      {/if}

      {#if events.length === 0}
        <p class="empty-small" style="margin-top: 8px;">No events yet.</p>
      {:else}
        <div class="events-list">
          {#each events as evt}
            <div class="event-card">
              <div class="event-info">
                <span class="event-title">{evt.title}</span>
                <span class="event-time">🕐 {new Date(evt.eventTime).toLocaleString()}</span>
                {#if evt.description}
                  <span class="event-desc">{evt.description}</span>
                {/if}
                <span class="event-by">by {evt.creatorName}</span>
              </div>
              <div class="event-actions">
                <button
                  on:click={() => respondEvent(evt.id, "going")}
                  class="btn-rsvp"
                  class:active={evt.myResponse === "going"}
                >
                  ✅ Going ({evt.goingCount})
                </button>
                <button
                  on:click={() => respondEvent(evt.id, "not_going")}
                  class="btn-rsvp btn-rsvp-no"
                  class:active={evt.myResponse === "not_going"}
                >
                  ❌ Not Going ({evt.notGoingCount})
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  <!-- Chat -->
  {#if myRole === "creator" || myRole === "member"}
    <div class="chat-section">
      <h4 class="section-label">💬 Group Chat</h4>
      <div class="chat-box" bind:this={chatBox}>
        {#if messages.length === 0}
          <p class="empty-chat">No messages yet. Say hello! 👋</p>
        {/if}
        {#each messages as msg}
          <div class="message" class:own={msg.userId === userId}>
            <div class="msg-meta">
              <span class="msg-author">{msg.userName}</span>
              <span class="msg-time">{msg.createdAt}</span>
            </div>
            <div class="msg-bubble">{msg.content}</div>
          </div>
        {/each}
      </div>

      <div class="chat-input">
        <div class="input-row">
          <button on:click={() => (showEmoji = !showEmoji)} class="emoji-btn" title="Emoji">😊</button>
          <input
            bind:value={newMessage}
            on:keydown={handleKeydown}
            placeholder="Send a message..."
            class="msg-input"
          />
          <button on:click={sendMessage} class="send-btn">Send</button>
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
  <p class="loading">Loading group...</p>
{/if}

<style>
  .group-detail { width: 100%; }

  /* ---- Header ---- */
  .group-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px 20px;
    margin-bottom: 12px;
    flex-wrap: wrap;
    gap: 12px;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 14px;
  }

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

  .group-name {
    font-size: 1.2rem;
    font-weight: 800;
    color: #0f1419;
    margin: 0 0 2px 0;
  }

  .group-desc {
    font-size: 13px;
    color: #536471;
    margin: 0;
  }

  .header-actions {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .btn-secondary {
    padding: 7px 16px;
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
  .btn-secondary:hover { background: #e8f5fd; transform: none; }

  .btn-danger {
    padding: 7px 16px;
    border: 1.5px solid #f4212e;
    background: none;
    color: #f4212e;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    width: auto;
  }
  .btn-danger:hover { background: #fde8e8; transform: none; }

  .btn-ghost {
    padding: 7px 16px;
    border: 1.5px solid #e7ecf0;
    background: none;
    color: #536471;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    width: auto;
  }
  .btn-ghost:hover { border-color: #536471; transform: none; }

  /* ---- Invite Panel ---- */
  .invite-panel {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 12px;
  }

  .panel-title {
    font-size: 14px;
    font-weight: 700;
    color: #0f1419;
    margin: 0 0 12px 0;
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
    align-items: center;
    gap: 10px;
    padding: 8px 0;
    border-bottom: 1px solid #f7f9fa;
  }

  .invite-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.85rem;
    font-weight: 700;
    flex-shrink: 0;
  }

  .invite-name {
    flex: 1;
    font-size: 14px;
    font-weight: 500;
    color: #0f1419;
  }

  .btn-invite {
    padding: 5px 14px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    width: auto;
  }
  .btn-invite:hover { background: #1a8cd8; transform: none; }

  .empty-small { color: #536471; font-size: 13px; margin: 0; }

  /* ---- Members ---- */
  .members-section {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 12px;
  }

  .section-label {
    font-size: 14px;
    font-weight: 700;
    color: #0f1419;
    margin: 0 0 12px 0;
  }

  .members-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;
  }

  .member-chip {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px 5px 6px;
    background: #f7f9fa;
    border: 1px solid #e7ecf0;
    border-radius: 999px;
    font-size: 13px;
  }

  .chip-avatar {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: linear-gradient(135deg, #1d9bf0, #764ba2);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.7rem;
    font-weight: 700;
  }

  .chip-name { color: #0f1419; font-weight: 500; }
  .crown { font-size: 0.8rem; }

  .pending-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    background: #fff8e6;
    border: 1px solid #fde68a;
    border-radius: 10px;
    margin-bottom: 6px;
    flex-wrap: wrap;
  }

  .pending-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: #fde68a;
    color: #b45309;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.85rem;
    font-weight: 700;
    flex-shrink: 0;
  }

  .pending-name { flex: 1; font-size: 14px; color: #0f1419; }

  .btn-accept {
    padding: 5px 14px;
    background: #00ba7c;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    width: auto;
  }
  .btn-accept:hover { background: #009e6a; transform: none; }

  .btn-decline {
    padding: 5px 14px;
    border: 1.5px solid #e7ecf0;
    background: white;
    color: #536471;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    width: auto;
  }
  .btn-decline:hover { border-color: #f4212e; color: #f4212e; transform: none; }

  /* ---- Events ---- */
  .events-section {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 12px;
  }

  .events-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .events-header .section-label { margin: 0; }

  .event-form {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-bottom: 14px;
    padding: 14px;
    background: #f7f9fa;
    border-radius: 12px;
    border: 1px solid #e7ecf0;
  }

  .event-input {
    padding: 9px 14px;
    border: 1.5px solid #e7ecf0;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    background: white;
    color: #0f1419;
  }
  .event-input:focus { outline: none; border-color: #1d9bf0; }

  .event-textarea {
    padding: 9px 14px;
    border: 1.5px solid #e7ecf0;
    border-radius: 10px;
    font-size: 14px;
    font-family: inherit;
    background: white;
    color: #0f1419;
    resize: vertical;
  }
  .event-textarea:focus { outline: none; border-color: #1d9bf0; }

  .btn-create-event {
    padding: 9px 20px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    align-self: flex-start;
    width: auto;
  }
  .btn-create-event:hover { background: #1a8cd8; transform: none; }

  .events-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .event-card {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 12px;
    padding: 12px 14px;
    background: #f7f9fa;
    border: 1px solid #e7ecf0;
    border-radius: 12px;
    flex-wrap: wrap;
  }

  .event-info {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1;
  }

  .event-title {
    font-size: 15px;
    font-weight: 700;
    color: #0f1419;
  }

  .event-time {
    font-size: 13px;
    color: #1d9bf0;
    font-weight: 500;
  }

  .event-desc {
    font-size: 13px;
    color: #536471;
  }

  .event-by {
    font-size: 12px;
    color: #aab8c2;
  }

  .event-actions {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
    align-items: center;
    flex-wrap: wrap;
  }

  .btn-rsvp {
    padding: 6px 14px;
    border: 1.5px solid #e7ecf0;
    background: white;
    color: #536471;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    width: auto;
    transition: all 0.15s;
  }
  .btn-rsvp:hover { border-color: #00ba7c; color: #00ba7c; transform: none; }
  .btn-rsvp.active { background: #e6f9f2; border-color: #00ba7c; color: #00ba7c; }

  .btn-rsvp-no:hover { border-color: #f4212e; color: #f4212e; transform: none; }
  .btn-rsvp-no.active { background: #fde8e8; border-color: #f4212e; color: #f4212e; }

  /* ---- Chat ---- */
  .chat-section {
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 16px;
    padding: 16px;
  }

  .chat-box {
    background: #f7f9fa;
    border-radius: 12px;
    padding: 14px;
    height: 340px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 12px;
    border: 1px solid #e7ecf0;
  }

  .empty-chat {
    text-align: center;
    color: #536471;
    padding: 40px 0;
    margin: auto;
  }

  .message {
    display: flex;
    flex-direction: column;
    align-self: flex-start;
    max-width: 75%;
  }

  .message.own {
    align-self: flex-end;
  }

  .msg-meta {
    display: flex;
    gap: 8px;
    align-items: baseline;
    margin-bottom: 3px;
    padding: 0 4px;
  }

  .msg-author {
    font-size: 12px;
    font-weight: 700;
    color: #0f1419;
  }

  .message.own .msg-author { color: #536471; }

  .msg-time {
    font-size: 11px;
    color: #aab8c2;
  }

  .msg-bubble {
    padding: 9px 14px;
    border-radius: 18px;
    background: white;
    border: 1px solid #e7ecf0;
    font-size: 14px;
    line-height: 1.5;
    color: #0f1419;
    word-wrap: break-word;
  }

  .message.own .msg-bubble {
    background: #1d9bf0;
    border-color: #1d9bf0;
    color: white;
    border-bottom-right-radius: 4px;
  }

  .message:not(.own) .msg-bubble {
    border-bottom-left-radius: 4px;
  }

  /* ---- Chat Input ---- */
  .chat-input { position: relative; }

  .input-row {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .emoji-btn {
    background: none;
    border: 1.5px solid #e7ecf0;
    border-radius: 8px;
    padding: 8px 10px;
    font-size: 1.2rem;
    cursor: pointer;
    transition: border-color 0.15s;
    width: auto;
    flex-shrink: 0;
  }
  .emoji-btn:hover { border-color: #1d9bf0; transform: none; }

  .msg-input {
    flex: 1;
    padding: 10px 16px;
    border: 1.5px solid #e7ecf0;
    border-radius: 999px;
    font-size: 14px;
    font-family: inherit;
    background: #f7f9fa;
    color: #0f1419;
    transition: all 0.2s;
    box-sizing: border-box;
    margin: 0;
  }
  .msg-input:focus {
    outline: none;
    border-color: #1d9bf0;
    background: white;
    box-shadow: 0 0 0 3px rgba(29,155,240,0.1);
  }

  .send-btn {
    padding: 9px 20px;
    background: #1d9bf0;
    color: white;
    border: none;
    border-radius: 999px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background 0.15s;
    width: auto;
    flex-shrink: 0;
  }
  .send-btn:hover { background: #1a8cd8; transform: none; }

  .emoji-picker {
    position: absolute;
    bottom: 52px;
    left: 0;
    background: white;
    border: 1px solid #e7ecf0;
    border-radius: 14px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    max-width: 280px;
    box-shadow: 0 4px 20px rgba(0,0,0,0.12);
    z-index: 10;
  }

  .emoji-item {
    background: none;
    border: none;
    font-size: 1.3rem;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    transition: background 0.15s;
    width: auto;
  }
  .emoji-item:hover { background: #f0f2f5; transform: none; }

  .loading { text-align: center; color: #536471; padding: 40px; }
</style>
