<script>
  import { api, fileUrl } from "../lib/api";
  import { onMount, onDestroy, tick } from "svelte";
  import { createEventDispatcher } from "svelte";
  import { sendWS, onWS } from "../lib/ws.js";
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
  let chatError = "";
  let chatBox;

  const CHAT_MAX = 500;
  let unsubWS;

  // Tab state
  let activeTab = "feed";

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
  let minEventTime = "";

  $: isMember = myRole === "creator" || myRole === "member";
  $: acceptedMembers = members.filter(m => m.status === "accepted");
  $: pendingMembers = members.filter(m => m.status === "pending");

  const TABS = [
    {
      id: "feed",
      label: "Feed",
      icon: `<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M19 3H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm-5 14H7v-2h7v2zm3-4H7v-2h10v2zm0-4H7V7h10v2z"/></svg>`,
    },
    {
      id: "chat",
      label: "Chat",
      icon: `<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"/></svg>`,
    },
    {
      id: "events",
      label: "Events",
      icon: `<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17 12h-5v5h5v-5zM16 1v2H8V1H6v2H5c-1.11 0-1.99.9-1.99 2L3 19c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2h-1V1h-2zm3 18H5V8h14v11z"/></svg>`,
    },
    {
      id: "members",
      label: "Members",
      icon: `<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>`,
    },
  ];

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
    if (newMessage.length > CHAT_MAX) {
      chatError = `Message must be ${CHAT_MAX} characters or less.`;
      return;
    }
    chatError = "";
    const sent = sendWS({ type: "group_message", groupId, content: newMessage });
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
    const member = members.find((m) => m.id === targetId);
    const confirmed = await showConfirm(
      "Are you sure you want to remove this member?",
      () => {},
      () => {},
      "Remove Member",
      {
        confirmText: "Remove",
        cancelText: "Cancel",
        confirmVariant: "danger",
        contextName: member?.name || "Member",
        contextAvatar: member?.avatar ? fileUrl(member.avatar) : "",
      }
    );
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
    const confirmed = await showConfirm("Leave this group?", () => {}, () => {}, "Leave Group");
    if (!confirmed) return;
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
    const selectedTime = new Date(newEvent.eventTime);
    if (Number.isNaN(selectedTime.getTime())) {
      showAlert("Please choose a valid date and time.");
      return;
    }
    if (selectedTime <= new Date()) {
      showAlert("Event time must be in the future.");
      return;
    }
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

  function setTab(id) {
    activeTab = id;
    if (id === "chat") {
      tick().then(scrollToBottom);
    }
  }

  function formatEventDate(dateStr) {
    const d = new Date(dateStr);
    return d.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });
  }

  function getLocalDateTimeInputValue(date) {
    const tzOffsetMs = date.getTimezoneOffset() * 60000;
    return new Date(date.getTime() - tzOffsetMs).toISOString().slice(0, 16);
  }

  function formatEventTime(dateStr) {
    const d = new Date(dateStr);
    return d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
  }

  function formatMsgTime(ts) {
    if (!ts) return "";
    const d = new Date(ts);
    return d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
  }

  $: if (showCreateEvent) {
    minEventTime = getLocalDateTimeInputValue(new Date());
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

  <!-- ─── Group Header ─── -->
  <div class="group-hero">
    <div class="hero-body">
      <div class="hero-avatar">
        {#if group.avatar}
          <img src={fileUrl(group.avatar)} alt={group.title} />
        {:else}
          <span>{group.title.charAt(0).toUpperCase()}</span>
        {/if}
      </div>
      <div class="hero-meta">
        <div class="hero-name-row">
          <h2 class="hero-name">{group.title}</h2>
          {#if myRole === "creator"}
            <span class="hero-badge creator">Creator</span>
          {:else if myRole === "member"}
            <span class="hero-badge member">Member</span>
          {/if}
        </div>
        {#if group.description}
          <p class="hero-desc">{group.description}</p>
        {/if}
        <div class="hero-stats">
          <span class="hero-stat">
            <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z"/></svg>
            {acceptedMembers.length} {acceptedMembers.length === 1 ? "member" : "members"}
          </span>
          <span class="hero-dot">·</span>
          <span class="hero-stat">{events.length} {events.length === 1 ? "event" : "events"}</span>
        </div>
      </div>
      <div class="hero-actions">
        {#if members.some(m => m.id === userId && m.status === "pending")}
          <button on:click={() => respondRequest(userId, "decline")} class="btn-cancel-req">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 15v-4H7l5-8v4h4l-5 8z"/></svg>
            Requested
          </button>
        {:else if isMember}
          <button on:click={() => { showInvite = !showInvite; if (showInvite) { loadAllUsers(); setTab("members"); } }} class="btn-secondary">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M15 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm-9-2V7H4v3H1v2h3v3h2v-3h3v-2H6zm9 4c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
            Invite
          </button>
        {/if}
        {#if myRole === "member"}
          <button on:click={leaveGroup} class="btn-danger">
            <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M10.09 15.59L11.5 17l5-5-5-5-1.41 1.41L12.67 11H3v2h9.67l-2.58 2.59zM19 3H5c-1.11 0-2 .9-2 2v4h2V5h14v14H5v-4H3v4c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2z"/></svg>
            Leave
          </button>
        {/if}
        <button on:click={() => dispatch("back")} class="btn-back">
          <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><path d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z"/></svg>
          Back
        </button>
      </div>
    </div>
  </div>

  <!-- ─── Tab Bar ─── -->
  <div class="tab-bar">
    {#each TABS as tab}
      <button
        class="tab-btn"
        class:active={activeTab === tab.id}
        on:click={() => setTab(tab.id)}
      >
        {@html tab.icon}
        <span>{tab.label}</span>
        {#if tab.id === "members" && pendingMembers.length > 0 && myRole === "creator"}
          <span class="tab-badge">{pendingMembers.length}</span>
        {/if}
      </button>
    {/each}
  </div>

  <!-- ─── Tab Content ─── -->
  <div class="tab-content">

    <!-- Feed Tab -->
    {#if activeTab === "feed"}
      {#if isMember}
        <GroupPosts
          groupId={groupId}
          groupTitle={group.title}
          members={members}
          userId={userId}
          myRole={myRole}
        />
      {:else}
        <div class="locked-state">
          <div class="locked-icon">
            <svg viewBox="0 0 24 24" width="36" height="36" fill="currentColor"><path d="M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zm-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2zm3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z"/></svg>
          </div>
          <h3 class="locked-title">Members Only</h3>
          <p class="locked-sub">Join the group to see and create posts.</p>
        </div>
      {/if}
    {/if}

    <!-- Chat Tab -->
    {#if activeTab === "chat"}
      {#if isMember}
        <div class="chat-panel">
          <div class="chat-messages" bind:this={chatBox}>
            {#if messages.length === 0}
              <div class="chat-empty">
                <svg viewBox="0 0 24 24" width="40" height="40" fill="currentColor" style="opacity:0.3;margin-bottom:12px"><path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"/></svg>
                <p>No messages yet — say hello!</p>
              </div>
            {:else}
              {#each messages as msg, i}
                {@const isOwn = msg.userId === userId}
                {@const showAvatar = !isOwn && (i === 0 || messages[i - 1].userId !== msg.userId)}
                {@const isGrouped = i > 0 && messages[i - 1].userId === msg.userId}
                <div class="msg-row" class:own={isOwn} class:grouped={isGrouped}>
                  {#if !isOwn}
                    <div class="msg-avatar-col">
                      {#if showAvatar}
                        <div class="msg-avatar">{msg.userName?.charAt(0).toUpperCase()}</div>
                      {:else}
                        <div class="msg-avatar-spacer"></div>
                      {/if}
                    </div>
                  {/if}
                  <div class="msg-content">
                    {#if showAvatar && !isOwn}
                      <span class="msg-author">@{msg.userName}</span>
                    {/if}
                    <div class="msg-bubble-wrap">
                      <div class="msg-bubble">{msg.content}</div>
                      <span class="msg-time">{formatMsgTime(msg.createdAt)}</span>
                    </div>
                  </div>
                </div>
              {/each}
            {/if}
          </div>

          <div class="chat-input-area">
            {#if showEmoji}
              <div class="emoji-picker">
                {#each emojis as emoji}
                  <button class="emoji-item" on:click={() => addEmoji(emoji)}>{emoji}</button>
                {/each}
              </div>
            {/if}
            <div class="chat-input-row">
              <button class="emoji-toggle" on:click={() => (showEmoji = !showEmoji)} title="Emoji">
                <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor"><path d="M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm3.5-9c.83 0 1.5-.67 1.5-1.5S16.33 8 15.5 8 14 8.67 14 9.5s.67 1.5 1.5 1.5zm-7 0c.83 0 1.5-.67 1.5-1.5S9.33 8 8.5 8 7 8.67 7 9.5 7.67 11 8.5 11zm3.5 6.5c2.33 0 4.31-1.46 5.11-3.5H6.89c.8 2.04 2.78 3.5 5.11 3.5z"/></svg>
              </button>
              <input
                bind:value={newMessage}
                on:keydown={handleKeydown}
                placeholder="Message {group.title}…"
                class="chat-input"
                class:chat-input-over={newMessage.length > CHAT_MAX}
              />
              <button class="send-btn" on:click={sendMessage} disabled={!newMessage.trim() || newMessage.length > CHAT_MAX} aria-label="Send message">
                <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"/></svg>
              </button>
            </div>
            <div class="chat-meta-row">
              {#if chatError}
                <span class="chat-error">{chatError}</span>
              {:else}
                <span></span>
              {/if}
              <span class="chat-counter" class:chat-counter-over={newMessage.length > CHAT_MAX}>
                {newMessage.length}/{CHAT_MAX}
              </span>
            </div>
          </div>
        </div>
      {:else}
        <div class="locked-state">
          <div class="locked-icon">
            <svg viewBox="0 0 24 24" width="36" height="36" fill="currentColor"><path d="M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zm-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2zm3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z"/></svg>
          </div>
          <h3 class="locked-title">Members Only</h3>
          <p class="locked-sub">Join the group to chat with members.</p>
        </div>
      {/if}
    {/if}

    <!-- Events Tab -->
    {#if activeTab === "events"}
      {#if isMember}
        <div class="events-panel">
          <div class="events-top-bar">
            <h3 class="panel-section-title">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17 12h-5v5h5v-5zM16 1v2H8V1H6v2H5c-1.11 0-1.99.9-1.99 2L3 19c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2h-1V1h-2zm3 18H5V8h14v11z"/></svg>
              {events.length} {events.length === 1 ? "Event" : "Events"}
            </h3>
            <button on:click={() => (showCreateEvent = !showCreateEvent)} class="btn-secondary">
              {#if showCreateEvent}
                <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
                Cancel
              {:else}
                <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
                New Event
              {/if}
            </button>
          </div>

          {#if showCreateEvent}
            <div class="event-create-form">
              <h4 class="form-subtitle">Create an Event</h4>
              <div class="form-row">
                <div class="form-field">
                  <label class="form-label" for="evt-title">Title *</label>
                  <input
                    id="evt-title"
                    bind:value={newEvent.title}
                    placeholder="What's happening?"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-row two-col">
                <div class="form-field">
                  <label class="form-label" for="evt-time">Date & Time *</label>
                  <input
                    id="evt-time"
                    type="datetime-local"
                    bind:value={newEvent.eventTime}
                    min={minEventTime}
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-field">
                <label class="form-label" for="evt-desc">Description</label>
                <textarea
                  id="evt-desc"
                  bind:value={newEvent.description}
                  placeholder="Optional details…"
                  class="form-input form-textarea"
                  rows="2"
                ></textarea>
              </div>
              <div class="form-footer">
                <button on:click={() => { showCreateEvent = false; newEvent = { title:'', description:'', eventTime:'' }; }} class="btn-ghost-sm">Cancel</button>
                <button on:click={createEvent} class="btn-primary" disabled={!newEvent.title.trim() || !newEvent.eventTime}>
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
                  Create Event
                </button>
              </div>
            </div>
          {/if}

          {#if events.length === 0}
            <div class="empty-panel">
              <svg viewBox="0 0 24 24" width="40" height="40" fill="currentColor" style="opacity:0.3"><path d="M17 12h-5v5h5v-5zM16 1v2H8V1H6v2H5c-1.11 0-1.99.9-1.99 2L3 19c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2h-1V1h-2zm3 18H5V8h14v11z"/></svg>
              <p class="empty-label">No events planned yet.</p>
              <p class="empty-sub">Create the first one above.</p>
            </div>
          {:else}
            <div class="events-list">
              {#each events as evt}
                <div class="event-card">
                  <div class="event-date-col">
                    <span class="event-day">{formatEventDate(evt.eventTime).split(" ")[1]}</span>
                    <span class="event-month">{formatEventDate(evt.eventTime).split(" ")[0]}</span>
                    <span class="event-year-time">{formatEventTime(evt.eventTime)}</span>
                  </div>
                  <div class="event-divider"></div>
                  <div class="event-info">
                    <h4 class="event-name">{evt.title}</h4>
                    {#if evt.description}
                      <p class="event-desc">{evt.description}</p>
                    {/if}
                    <span class="event-by">Organized by <strong>{evt.creatorName}</strong></span>
                  </div>
                  <div class="event-rsvp">
                    <button
                      class="rsvp-btn going"
                      class:active={evt.myResponse === "going"}
                      on:click={() => respondEvent(evt.id, "going")}
                    >
                      <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"/></svg>
                      Going · {evt.goingCount}
                    </button>
                    <button
                      class="rsvp-btn notgoing"
                      class:active={evt.myResponse === "not_going"}
                      on:click={() => respondEvent(evt.id, "not_going")}
                    >
                      <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
                      Can't · {evt.notGoingCount}
                    </button>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {:else}
        <div class="locked-state">
          <div class="locked-icon">
            <svg viewBox="0 0 24 24" width="36" height="36" fill="currentColor"><path d="M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zm-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2zm3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z"/></svg>
          </div>
          <h3 class="locked-title">Members Only</h3>
          <p class="locked-sub">Join the group to see events.</p>
        </div>
      {/if}
    {/if}

    <!-- Members Tab -->
    {#if activeTab === "members"}
      <div class="members-panel">

        <!-- Pending requests (creator only) -->
        {#if myRole === "creator" && pendingMembers.length > 0}
          <div class="panel-block requests-block">
            <h4 class="panel-block-title">
              <span class="requests-dot"></span>
              Join Requests ({pendingMembers.length})
            </h4>
            <div class="requests-list">
              {#each pendingMembers as pending}
                <div class="request-row">
                  <div class="member-avatar request-avatar">{pending.name.charAt(0).toUpperCase()}</div>
                  <div class="request-info">
                    <span class="member-name">@{pending.name}</span>
                    <span class="request-label">wants to join</span>
                  </div>
                  <div class="request-actions">
                    <button on:click={() => respondRequest(pending.id, "accept")} class="btn-accept-sm">Accept</button>
                    <button on:click={() => respondRequest(pending.id, "decline")} class="btn-decline-sm">Decline</button>
                  </div>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <!-- Invite panel -->
        {#if showInvite && isMember}
          <div class="panel-block invite-block">
            <div class="invite-header">
              <h4 class="panel-block-title">Invite People</h4>
              <button on:click={() => (showInvite = false)} class="btn-icon-close" title="Close">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
              </button>
            </div>
            <div class="invite-scroll">
              {#each allUsers.filter(u => !memberIds.has(u.id) && !members.some(m => m.id === u.id)) as user}
                <div class="invite-row">
                  <div class="member-avatar invite-av">
                    {#if user.avatar}
                      <img src={fileUrl(user.avatar)} alt={user.username} />
                    {:else}
                      {(user.username || user.firstName).charAt(0).toUpperCase()}
                    {/if}
                  </div>
                  <span class="member-name">@{user.username || user.firstName}</span>
                  <button on:click={() => inviteUser(user.id)} class="btn-invite-sm">
                    <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><path d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z"/></svg>
                    Invite
                  </button>
                </div>
              {:else}
                <p class="empty-small">Everyone has already been invited.</p>
              {/each}
            </div>
          </div>
        {/if}

        <!-- Members grid -->
        <div class="panel-block">
          <div class="members-header">
            <h4 class="panel-block-title">
              Members · {acceptedMembers.length}
            </h4>
          </div>
          <div class="members-grid">
            {#each acceptedMembers as member}
              <div class="member-card" class:is-creator={member.role === "creator"}>
                <div class="member-card-avatar" style={member.role === "creator" ? `box-shadow: 0 0 0 2px var(--primary)` : ``}>
                  {#if member.avatar}
                    <img src={fileUrl(member.avatar)} alt={member.name} />
                  {:else}
                    {member.name.charAt(0).toUpperCase()}
                  {/if}
                </div>
                <div class="member-card-info">
                  <span class="member-card-name">@{member.name}</span>
                  <span class="member-card-role" class:creator-role={member.role === "creator"}>
                    {member.role === "creator" ? "👑 Creator" : "Member"}
                  </span>
                </div>
                {#if myRole === "creator" && member.role !== "creator"}
                  <button on:click={() => removeMember(member.id)} class="btn-remove" title="Remove member">
                    <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/></svg>
                  </button>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      </div>
    {/if}

  </div>
</div>

{:else}
  <div class="detail-loading">
    <div class="detail-skeleton">
      <div class="sk-hero-body">
        <div class="sk-circle-lg"></div>
        <div class="sk-lines">
          <div class="sk-line w60"></div>
          <div class="sk-line w40"></div>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .group-detail {
    width: min(100%, 1060px);
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  /* ─── Header ─── */
  .group-hero {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    overflow: hidden;
    margin-bottom: 6px;
    box-shadow: var(--card-shadow);
  }

  .hero-body {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 16px 20px;
  }

  .hero-avatar {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    border: 3px solid var(--card-bg);
    background: linear-gradient(135deg, var(--primary-subtle), var(--nav-active-bg));
    color: var(--primary);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.9rem;
    font-weight: 900;
    flex-shrink: 0;
    overflow: hidden;
    box-shadow: 0 2px 12px rgba(0,0,0,0.25);
    letter-spacing: -0.02em;
  }

  .hero-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .hero-meta {
    flex: 1;
    min-width: 0;
  }

  .hero-name-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    margin-bottom: 3px;
  }

  .hero-name {
    font-size: 1.35rem;
    font-weight: 900;
    color: var(--text);
    margin: 0;
    letter-spacing: -0.02em;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .hero-badge {
    font-size: 10px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    flex-shrink: 0;
  }

  .hero-badge.creator {
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
  }

  .hero-badge.member {
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .hero-desc {
    font-size: 13px;
    color: var(--muted);
    margin: 0 0 6px;
    line-height: 1.5;
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .hero-stats {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .hero-stat {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    color: var(--muted-2);
    font-weight: 500;
  }

  .hero-dot {
    color: var(--border-strong);
    font-size: 12px;
  }

  .hero-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    flex-shrink: 0;
  }

  /* ─── Hero buttons ─── */
  .btn-secondary {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    border: 1px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: background 0.18s;
    width: auto;
  }

  .btn-secondary:hover { background: var(--nav-active-bg); }

  .btn-danger {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    border: 1px solid var(--danger);
    background: var(--danger-subtle);
    color: var(--danger);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: opacity 0.18s;
    width: auto;
  }

  .btn-danger:hover { opacity: 0.8; }

  .btn-back {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-2);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: all 0.18s;
    width: auto;
  }

  .btn-back:hover {
    border-color: var(--primary-border);
    color: var(--text);
    background: var(--primary-subtle);
  }

  .btn-cancel-req {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 7px 14px;
    border: 1px solid var(--warning-border, rgba(250,166,26,0.4));
    background: var(--warning-subtle, rgba(250,166,26,0.12));
    color: var(--warning, #FAA61A);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: opacity 0.18s;
    width: auto;
  }

  .btn-cancel-req:hover { opacity: 0.75; }

  /* ─── Tab Bar ─── */
  .tab-bar {
    display: flex;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 4px;
    gap: 2px;
    margin-bottom: 10px;
    box-shadow: var(--card-shadow);
    overflow-x: auto;
    scrollbar-width: none;
  }

  .tab-bar::-webkit-scrollbar { display: none; }

  .tab-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 9px 18px;
    border: none;
    background: transparent;
    color: var(--muted);
    border-radius: calc(var(--radius-md) - 4px);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: background 0.18s, color 0.18s;
    white-space: nowrap;
    position: relative;
    width: auto;
    flex: 1;
    justify-content: center;
  }

  .tab-btn:hover {
    background: var(--nav-hover-bg);
    color: var(--text-2);
  }

  .tab-btn.active {
    background: var(--primary-subtle);
    color: var(--primary);
    font-weight: 700;
  }

  .tab-badge {
    background: var(--danger);
    color: #fff;
    border-radius: 999px;
    font-size: 10px;
    font-weight: 800;
    padding: 1px 6px;
    min-width: 18px;
    text-align: center;
    line-height: 16px;
  }

  /* ─── Tab Content Wrapper ─── */
  .tab-content {
    min-height: 320px;
    width: 100%;
  }

  /* ─── Locked state ─── */
  .locked-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 64px 24px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    text-align: center;
    box-shadow: var(--card-shadow);
  }

  .locked-icon {
    color: var(--muted);
    opacity: 0.4;
    margin-bottom: 16px;
  }

  .locked-title {
    font-size: 17px;
    font-weight: 800;
    color: var(--text);
    margin: 0 0 8px;
  }

  .locked-sub {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  /* ─── Chat Panel ─── */
  .chat-panel {
    display: flex;
    flex-direction: column;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    overflow: hidden;
    box-shadow: var(--card-shadow);
    height: 560px;
  }

  .chat-messages {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
    display: flex;
    flex-direction: column;
    gap: 2px;
    background: var(--thread-bg, var(--surface));
    scrollbar-width: thin;
    scrollbar-color: var(--border) transparent;
  }

  .chat-messages::-webkit-scrollbar { width: 4px; }
  .chat-messages::-webkit-scrollbar-thumb { background: var(--border); border-radius: 4px; }

  .chat-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    color: var(--muted);
    font-size: 14px;
  }

  /* Messages */
  .msg-row {
    display: flex;
    gap: 10px;
    align-items: flex-end;
    padding: 1px 0;
  }

  .msg-row.own {
    flex-direction: row-reverse;
  }

  .msg-row.grouped {
    padding-top: 1px;
  }

  .msg-avatar-col {
    flex-shrink: 0;
    width: 32px;
  }

  .msg-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    font-size: 0.8rem;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .msg-avatar-spacer {
    width: 32px;
    height: 4px;
  }

  .msg-content {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-width: 72%;
    min-width: 0;
  }

  .msg-row.own .msg-content {
    align-items: flex-end;
  }

  .msg-author {
    font-size: 11px;
    font-weight: 700;
    color: var(--primary);
    padding: 0 4px;
  }

  .msg-bubble-wrap {
    display: flex;
    align-items: flex-end;
    gap: 6px;
    min-width: 0;
    max-width: 100%;
  }

  .msg-row.own .msg-bubble-wrap {
    flex-direction: row-reverse;
  }

  .msg-bubble {
    padding: 9px 14px;
    border-radius: 18px;
    background: var(--bubble-bg, var(--card-bg));
    border: 1px solid var(--bubble-border, var(--border));
    font-size: 14px;
    line-height: 1.55;
    color: var(--bubble-text, var(--text));
    word-break: break-word;
    overflow-wrap: anywhere;
    max-width: 100%;
    min-width: 0;
    border-bottom-left-radius: 4px;
  }

  .msg-row.own .msg-bubble {
    background: var(--primary);
    border-color: var(--primary);
    color: #fff;
    border-bottom-left-radius: 18px;
    border-bottom-right-radius: 4px;
  }

  .msg-time {
    font-size: 10px;
    color: var(--muted-2);
    white-space: nowrap;
    flex-shrink: 0;
    padding-bottom: 2px;
  }

  /* Chat Input */
  .chat-input-area {
    position: relative;
    padding: 12px 14px;
    border-top: 1px solid var(--border-subtle);
    background: var(--card-bg);
  }

  .chat-input-row {
    display: flex;
    align-items: center;
    gap: 8px;
    background: var(--input-bg);
    border: 1.5px solid var(--input-border);
    border-radius: 999px;
    padding: 4px 4px 4px 14px;
    transition: border-color 0.2s;
  }

  .chat-input-row:focus-within {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .emoji-toggle {
    background: none;
    border: none;
    color: var(--muted);
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: auto;
    transition: color 0.18s, background 0.18s;
  }

  .emoji-toggle:hover {
    color: var(--primary);
    background: var(--primary-subtle);
  }

  .chat-input {
    flex: 1;
    border: none;
    background: transparent;
    font-size: 14px;
    color: var(--text);
    outline: none;
    padding: 6px 0;
    font-family: inherit;
  }

  .chat-input::placeholder { color: var(--placeholder); }

  .chat-input-over {
    border-color: var(--danger) !important;
  }

  .chat-meta-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 2px 2px 0;
  }

  .chat-error {
    font-size: 11px;
    color: var(--danger);
    font-weight: 500;
  }

  .chat-counter {
    font-size: 11px;
    color: var(--muted);
    text-align: right;
  }

  .chat-counter-over {
    color: var(--danger);
    font-weight: 600;
  }

  .send-btn {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: #fff;
    border: none;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    transition: transform 0.18s, box-shadow 0.18s, opacity 0.18s;
  }

  .send-btn:hover:not(:disabled) {
    transform: scale(1.08);
    box-shadow: 0 2px 12px var(--primary-glow);
  }

  .send-btn:disabled { opacity: 0.45; cursor: not-allowed; }

  .emoji-picker {
    position: absolute;
    bottom: calc(100% + 6px);
    left: 14px;
    background: var(--glass-bg, var(--card-bg));
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 2px;
    max-width: 280px;
    box-shadow: var(--shadow-lg);
    z-index: 20;
    animation: rise-up 0.16s ease;
  }

  @keyframes rise-up {
    from { opacity: 0; transform: translateY(6px); }
    to { opacity: 1; transform: translateY(0); }
  }

  .emoji-item {
    background: none;
    border: none;
    font-size: 1.2rem;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    width: auto;
    transition: background 0.15s;
  }

  .emoji-item:hover { background: var(--nav-hover-bg); }

  /* ─── Events Panel ─── */
  .events-panel {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .events-top-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 14px 18px;
    box-shadow: var(--card-shadow);
  }

  .panel-section-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    font-weight: 700;
    color: var(--text);
    margin: 0;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }

  /* Event create form */
  .event-create-form {
    background: var(--card-bg);
    border: 1px solid var(--primary-border);
    border-radius: var(--radius-md);
    padding: 20px;
    box-shadow: 0 0 0 3px var(--primary-subtle);
    animation: slide-down 0.18s ease;
  }

  @keyframes slide-down {
    from { opacity: 0; transform: translateY(-8px); }
    to { opacity: 1; transform: translateY(0); }
  }

  .form-subtitle {
    font-size: 14px;
    font-weight: 700;
    color: var(--text);
    margin: 0 0 16px;
  }

  .form-row {
    margin-bottom: 12px;
  }

  .form-field {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .form-label {
    font-size: 11px;
    font-weight: 700;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.07em;
  }

  .form-input {
    padding: 10px 14px;
    border: 1.5px solid var(--input-border);
    border-radius: var(--radius-sm);
    font-size: 14px;
    font-family: inherit;
    background: var(--input-bg);
    color: var(--text);
    transition: border-color 0.2s, box-shadow 0.2s;
    box-sizing: border-box;
    width: 100%;
  }

  .form-input::placeholder { color: var(--placeholder); }

  .form-input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .form-textarea {
    resize: vertical;
    min-height: 70px;
    line-height: 1.6;
  }

  .form-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 16px;
    padding-top: 14px;
    border-top: 1px solid var(--border-subtle);
  }

  .btn-primary {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 8px 20px;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    cursor: pointer;
    transition: transform 0.18s, box-shadow 0.18s;
    width: auto;
  }

  .btn-primary:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 4px 14px var(--primary-glow);
  }

  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

  .btn-ghost-sm {
    padding: 8px 16px;
    background: transparent;
    border: 1px solid var(--border);
    color: var(--muted);
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.18s;
    width: auto;
  }

  .btn-ghost-sm:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  /* Events list */
  .events-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .event-card {
    display: flex;
    align-items: center;
    gap: 0;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    overflow: hidden;
    box-shadow: var(--card-shadow);
    transition: transform 0.2s, box-shadow 0.2s;
  }

  .event-card:hover {
    transform: translateY(-1px);
    box-shadow: var(--shadow-md);
  }

  .event-date-col {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 16px 18px;
    background: var(--primary-subtle);
    border-right: 1px solid var(--primary-border);
    min-width: 72px;
    gap: 0;
  }

  .event-day {
    font-size: 1.6rem;
    font-weight: 900;
    color: var(--primary);
    line-height: 1;
  }

  .event-month {
    font-size: 11px;
    font-weight: 700;
    color: var(--primary);
    text-transform: uppercase;
    letter-spacing: 0.06em;
    margin-top: 1px;
  }

  .event-year-time {
    font-size: 10px;
    color: var(--muted);
    margin-top: 4px;
    font-weight: 500;
  }

  .event-divider {
    width: 1px;
    background: var(--border-subtle);
    align-self: stretch;
    display: none;
  }

  .event-info {
    flex: 1;
    padding: 14px 16px;
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
  }

  .event-name {
    font-size: 15px;
    font-weight: 700;
    color: var(--text);
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .event-desc {
    font-size: 13px;
    color: var(--text-2);
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .event-by {
    font-size: 11px;
    color: var(--muted);
  }

  .event-rsvp {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 14px 14px;
    flex-shrink: 0;
  }

  .rsvp-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 6px 12px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: all 0.18s;
    white-space: nowrap;
    width: auto;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
  }

  .rsvp-btn.going:hover, .rsvp-btn.going.active {
    border-color: var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
  }

  .rsvp-btn.notgoing:hover, .rsvp-btn.notgoing.active {
    border-color: var(--danger);
    background: var(--danger-subtle);
    color: var(--danger);
  }

  /* Empty panel */
  .empty-panel {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 48px 24px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    text-align: center;
    color: var(--muted);
  }

  .empty-label {
    font-size: 15px;
    font-weight: 700;
    color: var(--text);
    margin: 12px 0 4px;
  }

  .empty-sub {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
  }

  /* ─── Members Panel ─── */
  .members-panel {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .panel-block {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    padding: 18px 20px;
    box-shadow: var(--card-shadow);
  }

  .requests-block {
    border-color: var(--warning-border, rgba(250,166,26,0.4));
    background: var(--warning-subtle, rgba(250,166,26,0.06));
  }

  .panel-block-title {
    font-size: 12px;
    font-weight: 800;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.08em;
    margin: 0 0 14px;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .requests-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--warning, #FAA61A);
    flex-shrink: 0;
    box-shadow: 0 0 6px var(--warning, #FAA61A);
  }

  /* Requests list */
  .requests-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .request-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 14px;
    background: var(--card-bg);
    border: 1px solid var(--border);
    border-radius: 10px;
  }

  .request-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .request-label {
    font-size: 11px;
    color: var(--muted);
  }

  .request-actions {
    display: flex;
    gap: 6px;
    flex-shrink: 0;
  }

  .btn-accept-sm {
    padding: 5px 12px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: background 0.18s;
    width: auto;
  }

  .btn-accept-sm:hover { background: var(--nav-active-bg); }

  .btn-decline-sm {
    padding: 5px 12px;
    background: transparent;
    color: var(--muted);
    border: 1px solid var(--border);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: all 0.18s;
    width: auto;
  }

  .btn-decline-sm:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  /* Invite block */
  .invite-block {
    border-color: var(--primary-border);
    box-shadow: 0 0 0 2px var(--primary-subtle);
    animation: slide-down 0.18s ease;
  }

  .invite-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .invite-header .panel-block-title { margin: 0; }

  .btn-icon-close {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.18s;
    flex-shrink: 0;
    padding: 0;
    width: auto;
  }

  .btn-icon-close:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle);
  }

  .invite-scroll {
    display: flex;
    flex-direction: column;
    gap: 6px;
    max-height: 240px;
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: var(--border) transparent;
  }

  .invite-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 0;
    border-bottom: 1px solid var(--border-subtle);
  }

  .invite-row:last-child { border-bottom: none; }

  .btn-invite-sm {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 5px 12px;
    background: var(--primary-subtle);
    color: var(--primary);
    border: 1px solid var(--primary-border);
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    cursor: pointer;
    transition: background 0.18s;
    white-space: nowrap;
    width: auto;
    flex-shrink: 0;
  }

  .btn-invite-sm:hover { background: var(--nav-active-bg); }

  /* Members grid */
  .members-header {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    margin-bottom: 16px;
  }

  .members-header .panel-block-title { margin: 0; }

  .members-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 10px;
  }

  .member-card {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    transition: border-color 0.18s, box-shadow 0.18s;
    position: relative;
  }

  .member-card:hover {
    border-color: var(--card-hover-border);
    box-shadow: var(--shadow-md);
  }

  .member-card.is-creator {
    border-color: var(--primary-border);
    background: var(--primary-subtle);
  }

  .member-card-avatar {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    font-size: 0.95rem;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .member-card-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    border-radius: 50%;
  }

  .member-card-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .member-card-name {
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .member-card-role {
    font-size: 10px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: 0.06em;
    font-weight: 600;
  }

  .member-card-role.creator-role {
    color: var(--primary);
  }

  .member-name {
    font-size: 14px;
    font-weight: 600;
    color: var(--text);
    word-break: break-word;
    overflow-wrap: anywhere;
  }

  .member-avatar {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    font-size: 0.9rem;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .member-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .btn-remove {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: var(--danger-subtle);
    border: 1px solid var(--danger);
    color: var(--danger);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: opacity 0.18s;
    flex-shrink: 0;
    padding: 0;
    opacity: 0;
    width: auto;
  }

  .member-card:hover .btn-remove { opacity: 1; }

  .empty-small {
    font-size: 13px;
    color: var(--muted);
    margin: 0;
    text-align: center;
    padding: 12px 0;
  }

  /* ─── Skeleton loading ─── */
  .detail-loading { width: 100%; }

  .detail-skeleton {
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: var(--radius-md);
    overflow: hidden;
  }

  .sk-hero-body {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 16px 20px;
  }

  .sk-circle-lg {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    background: var(--border);
    border: 3px solid var(--card-bg);
    flex-shrink: 0;
    animation: shimmer 1.4s ease infinite;
  }

  .sk-lines {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .sk-line {
    height: 12px;
    border-radius: 6px;
    background: var(--border);
    animation: shimmer 1.4s ease infinite;
  }

  .sk-line.w60 { width: 60%; }
  .sk-line.w40 { width: 40%; }

  @keyframes shimmer {
    0%, 100% { opacity: 0.45; }
    50% { opacity: 0.9; }
  }

  /* ─── Responsive ─── */
  @media (max-width: 680px) {
    .hero-body { flex-wrap: wrap; }
    .hero-actions { width: 100%; justify-content: flex-start; }
    .tab-btn span { display: none; }
    .tab-btn { padding: 10px 14px; }
    .members-grid { grid-template-columns: 1fr 1fr; }
    .chat-panel { height: 480px; }
    .event-card { flex-wrap: wrap; }
    .event-rsvp { flex-direction: row; padding: 0 14px 14px; width: 100%; }
  }

  @media (max-width: 420px) {
    .members-grid { grid-template-columns: 1fr; }
  }
</style>
