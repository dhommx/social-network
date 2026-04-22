<script>
  import { api } from "../api";
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";
  import { sendWS, onWS } from "../ws.js";
  import { showAlert, showConfirm } from "../stores/dialogStore.js";
  import GroupPosts from "../components/GroupPosts.svelte";

  const dispatch = createEventDispatcher();

  export let groupId;

  let group = null;
  let members = [];
  let myRole = "";
  let userId = 0;
  let messages = [];
  let newMessage = "";
  let chatBox;
  let unsubWS;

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

  function sendMessage() {
    if (!newMessage.trim()) return;

    const sent = sendWS({
      type: "group_message",
      groupId: groupId,
      content: newMessage,
    });

    if (sent) newMessage = "";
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
      showAlert(e.message);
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
      showAlert(e.message);
    }
  }

  async function removeMember(targetId) {
    const confirmed = await showConfirm("Remove this member from the group?", () => {}, () => {}, "Remove Member");
    if (!confirmed) return;
    try {
      await api("/group-remove-member", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ groupId, targetId }),
      });
      loadGroup();
    } catch (e) {
      showAlert(e.message);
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
      showAlert(e.message);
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
      showAlert(e.message);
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
      showAlert(e.message);
    }
  }


  onMount(async () => {
    await loadGroup();
    await loadMessages();
    await loadEvents();
    unsubWS = onWS("group", (data) => {
      if (data.type === "group_message" && data.groupId === groupId) {
        messages = [...messages, data];
        scrollToBottom();
      } else if (data.type === "group_event" && data.groupId === groupId) {
        loadEvents();
      }
    });
  });

  onDestroy(() => {
    if (unsubWS) unsubWS();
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
      {#if members.some(m => m.id === userId && m.status === "pending")}
        <button on:click={() => respondRequest(userId, "decline")} style="padding: 7px 14px; border: 1px solid rgba(251, 146, 60, 0.5); background: rgba(251, 146, 60, 0.15); color: #ffb366; border-radius: 999px; font-size: 12px; font-weight: 700; cursor: pointer;">⏳ Cancel Request</button>
      {:else if myRole === "creator" || myRole === "member"}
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
          {#if myRole === "creator" && member.role !== "creator"}
            <button on:click={() => removeMember(member.id)} class="btn-remove-member">Remove</button>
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

  <!-- Group Posts -->
  <GroupPosts
    groupId={groupId}
    groupTitle={group.title}
    members={members}
    userId={userId}
    myRole={myRole}
  />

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
  .group-detail {
    width: 100%;
  }

  .group-header,
  .invite-panel,
  .members-section,
  .events-section,
  .chat-section,
  .event-card {
    background: var(--glass-bg);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-lg);
  }

  .group-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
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
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.3rem;
    font-weight: 700;
    flex-shrink: 0;
  }

  .group-name {
    font-size: 1.2rem;
    color: var(--text);
    margin: 0 0 2px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .group-desc {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  .header-actions {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .btn-secondary,
  .btn-ghost,
  .btn-decline,
  .btn-rsvp,
  .btn-rsvp-no {
    padding: 7px 14px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    width: auto;
    transition: all 0.2s;
  }

  .btn-secondary {
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
  }

  .btn-secondary:hover {
    background: var(--nav-active-bg);
  }

  .btn-pending {
    padding: 7px 14px;
    border: 1px solid var(--warning-border, rgba(251, 146, 60, 0.5));
    background: var(--warning-subtle, rgba(251, 146, 60, 0.15));
    color: var(--warning);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
    cursor: pointer;
  }

  .btn-pending:hover {
    opacity: 0.85;
  }

  .btn-danger {
    padding: 7px 14px;
    border: 1px solid var(--danger);
    background: var(--danger-subtle);
    color: var(--danger);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
  }

  .btn-danger:hover {
    opacity: 0.85;
  }

  .btn-ghost {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-2);
  }

  .btn-ghost:hover {
    border-color: var(--primary-border);
    color: var(--text);
  }

  .invite-panel,
  .members-section,
  .events-section,
  .chat-section {
    padding: 16px;
    margin-bottom: 12px;
  }

  .panel-title,
  .section-label {
    font-size: 13px;
    color: var(--text);
    margin: 0 0 12px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .invite-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 220px;
    overflow-y: auto;
  }

  .invite-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 0;
    border-bottom: 1px solid var(--border-subtle);
  }

  .invite-avatar,
  .chip-avatar,
  .pending-avatar {
    border-radius: 50%;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    flex-shrink: 0;
  }

  .invite-avatar,
  .pending-avatar {
    width: 32px;
    height: 32px;
    font-size: 0.85rem;
  }

  .chip-avatar {
    width: 22px;
    height: 22px;
    font-size: 0.7rem;
  }

  .invite-name,
  .chip-name,
  .pending-name,
  .event-title {
    color: var(--text);
  }

  .invite-name {
    flex: 1;
    font-size: 14px;
  }

  .btn-invite,
  .btn-accept,
  .btn-create-event,
  .btn-create-post,
  .send-btn {
    padding: 7px 14px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    width: auto;
  }

  .btn-invite:hover,
  .btn-accept:hover,
  .btn-create-event:hover,
  .btn-create-post:hover,
  .send-btn:hover {
    background: var(--nav-active-bg);
  }

  .empty-small {
    color: var(--muted);
    font-size: 13px;
    margin: 0;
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
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 999px;
    font-size: 13px;
  }

  .btn-remove-member {
    margin-left: 6px;
    padding: 2px 8px;
    border: 1px solid var(--danger);
    background: var(--danger-subtle);
    color: var(--danger);
    border-radius: 999px;
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
  }

  .btn-remove-member:hover {
    opacity: 0.85;
  }

  .crown {
    font-size: 0.8rem;
  }

  .pending-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    background: var(--warning-subtle, rgba(255, 184, 77, 0.12));
    border: 1px solid var(--warning-border, rgba(255, 184, 77, 0.35));
    border-radius: 10px;
    margin-bottom: 6px;
    flex-wrap: wrap;
  }

  .pending-name {
    flex: 1;
    font-size: 13px;
  }

  .btn-decline {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
  }

  .btn-decline:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .events-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .events-header .section-label {
    margin: 0;
  }

  .event-form {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-bottom: 14px;
    padding: 14px;
    background: var(--card-bg-solid);
    border-radius: 12px;
    border: 1px solid var(--border);
  }

  .event-input,
  .event-textarea,
  .msg-input,
  .comment-input {
    padding: 9px 12px;
    border: 1.5px solid var(--input-border);
    border-radius: 10px;
    font-size: 13px;
    font-family: inherit;
    background: var(--input-bg);
    color: var(--text);
  }

  .event-textarea {
    resize: vertical;
  }

  .event-input:focus,
  .event-textarea:focus,
  .msg-input:focus,
  .comment-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .btn-create-event {
    align-self: flex-start;
  }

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
    flex-wrap: wrap;
  }

  .event-info {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1;
  }

  .event-title {
    font-size: 14px;
    font-weight: 700;
  }

  .event-time {
    font-size: 12px;
    color: var(--primary);
    font-weight: 600;
  }

  .event-desc {
    font-size: 13px;
    color: var(--text-2);
  }

  .event-by {
    font-size: 12px;
    color: var(--muted);
  }

  .event-actions {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
    align-items: center;
    flex-wrap: wrap;
  }

  .btn-rsvp {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
  }

  .btn-rsvp:hover,
  .btn-rsvp.active {
    border-color: var(--primary-border);
    color: var(--text);
    background: var(--nav-active-bg);
  }

  .btn-rsvp-no:hover,
  .btn-rsvp-no.active {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .chat-box {
    border-radius: 12px;
    padding: 14px;
    height: 340px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-bottom: 12px;
    border: 1px solid var(--chat-border);
    background: var(--thread-bg);
  }

  .empty-chat {
    text-align: center;
    color: var(--muted);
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
    font-size: 11px;
    font-weight: 700;
    color: var(--text);
  }

  .message.own .msg-author {
    color: var(--muted);
  }

  .msg-time {
    font-size: 10px;
    color: var(--muted);
  }

  .msg-bubble {
    padding: 9px 14px;
    border-radius: 18px;
    background: var(--bubble-bg);
    border: 1px solid var(--bubble-border);
    font-size: 14px;
    line-height: 1.5;
    color: var(--bubble-text);
    word-wrap: break-word;
  }

  .message.own .msg-bubble {
    background: var(--own-bubble-bg);
    border-color: var(--own-bubble-border);
    color: var(--text);
    border-bottom-right-radius: 4px;
  }

  .message:not(.own) .msg-bubble {
    border-bottom-left-radius: 4px;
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
    background: var(--primary-subtle);
    border: 1px solid var(--bubble-border);
    color: var(--primary);
    border-radius: 8px;
    padding: 8px 10px;
    font-size: 1.1rem;
    cursor: pointer;
    width: auto;
    flex-shrink: 0;
  }

  .emoji-btn:hover {
    background: var(--nav-active-bg);
  }

  .msg-input {
    flex: 1;
    border-radius: 999px;
    box-sizing: border-box;
    margin: 0;
  }

  .comment-input {
    flex: 1;
    border-radius: 999px;
    box-sizing: border-box;
    margin: 0;
  }

  .btn-create-post:disabled,
  .comment-input:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .send-btn {
    flex-shrink: 0;
  }

  .emoji-picker {
    position: absolute;
    bottom: 52px;
    left: 0;
    background: var(--glass-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid var(--chat-border);
    border-radius: 14px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    max-width: 280px;
    box-shadow: var(--shadow-lg);
    z-index: 10;
    animation: rise-in 0.18s ease;
  }

  .emoji-item {
    background: none;
    border: none;
    font-size: 1.25rem;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    width: auto;
  }

  .emoji-item:hover {
    background: var(--nav-hover-bg);
  }

  .loading {
    text-align: center;
    color: var(--muted);
    padding: 40px;
  }

  @media (max-width: 720px) {
    .header-actions,
    .events-header,
    .event-actions,
    .input-row {
      flex-wrap: wrap;
    }

    .message {
      max-width: 90%;
    }
  }
</style>
