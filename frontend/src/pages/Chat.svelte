<script>
  import { onMount, onDestroy } from "svelte";
  import { api, fileUrl } from "../api";
  import { onWS, sendWS } from "../ws.js";

  const EMOJIS = ["😀","😂","😍","🥰","😎","😭","😅","🤔","😱","🥳","❤️","👍","🔥","✨","🎉","😢","😡","🤣","😊","💪"];

  let conversations = [];
  let selectedUser = null;
  let messages = [];
  let newMessage = "";
  let showEmojiPicker = false;
  let messagesEnd;
  let currentUserId = null;
  let unsubWS;
  let presence = null;
  let presenceTimer;
  let presenceText = "";

  onMount(async () => {
    const me = await api("/me").catch(() => null);
    if (me) currentUserId = me.id;
    await loadConversations();
    unsubWS = onWS("chat", (data) => {
      if (data.type === "direct_message") {
        if (selectedUser && (data.senderId === selectedUser.userId || data.receiverId === selectedUser.userId)) {
          messages = [...messages, data];
          scrollToBottom();
        }
        loadConversations();
      }
    });
  });

  onDestroy(() => {
    if (unsubWS) unsubWS();
    if (presenceTimer) clearInterval(presenceTimer);
  });

  async function loadConversations() {
    const res = await api("/dm-conversations").catch(() => []);
    conversations = Array.isArray(res) ? res : [];
  }

  async function openConversation(user) {
    selectedUser = user;
    showEmojiPicker = false;
    newMessage = "";
    presence = null;
    
    // Immediately hide unread badge
    conversations = conversations.map((c) => 
      c.userId === user.userId ? { ...c, unreadCount: 0 } : c
    );
    
    await loadPresence(user.userId);
    if (presenceTimer) clearInterval(presenceTimer);
    presenceTimer = setInterval(() => loadPresence(user.userId), 15000);
    const res = await api(`/dm-messages?userId=${user.userId}`).catch(() => []);
    messages = Array.isArray(res) ? res : [];
    scrollToBottom();
  }

  function sendMessage() {
    if (!newMessage.trim() || !selectedUser) return;
    const sent = sendWS({ type: "direct_message", receiverId: selectedUser.userId, content: newMessage });
    if (sent) { newMessage = ""; showEmojiPicker = false; }
  }

  function handleKeydown(e) {
    if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); sendMessage(); }
  }

  function addEmoji(emoji) { newMessage += emoji; showEmojiPicker = false; }

  function scrollToBottom() {
    setTimeout(() => messagesEnd?.scrollIntoView({ behavior: "smooth" }), 50);
  }

  function formatTime(ts) {
    if (!ts) return "";
    return new Date(ts.includes("T") ? ts : ts + "Z")
      .toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  }

  async function loadPresence(userId) {
    const res = await api(`/presence?userId=${userId}`).catch(() => null);
    presence = res && typeof res === "object" ? res : null;
  }

  function getPresenceText(user, status) {
    if (!user) return "";
    if (!status) return "";
    if (status.online) return "Active now";
    return "Offline";
  }

  $: presenceText = getPresenceText(selectedUser, presence);
</script>

<div class="chat-wrap">
  <!-- ── Sidebar ── -->
  <aside class="sidebar">
    <div class="sidebar-top">
      <h2>Messages</h2>
    </div>
    <div class="conv-list">
      {#if conversations.length === 0}
        <p class="hint">Follow someone to start chatting</p>
      {/if}
      {#each conversations as conv}
        <button
          class="conv-row"
          class:active={selectedUser?.userId === conv.userId}
          on:click={() => openConversation(conv)}
        >
          <div class="av av-md">
            {#if conv.avatar}
              <img src={fileUrl(conv.avatar)} alt="" />
            {:else}
              {conv.name.charAt(0).toUpperCase()}
            {/if}
          </div>
          <div class="conv-text">
            <div class="conv-header">
              <span class="conv-name">{conv.name}</span>
              {#if conv.unreadCount > 0}
                <span class="conv-badge">{conv.unreadCount > 9 ? '9+' : conv.unreadCount}</span>
              {/if}
            </div>
            {#if conv.username || conv.nickname}
              <span class="conv-username">@{conv.username || conv.nickname}</span>
            {/if}
            <span class="conv-preview">
              {conv.lastMessage ? conv.lastMessage.slice(0,40) + (conv.lastMessage.length > 40 ? "…" : "") : "No messages yet"}
            </span>
          </div>
        </button>
      {/each}
    </div>
  </aside>

  <!-- ── Thread ── -->
  <main class="thread">
    {#if !selectedUser}
      <div class="empty-state">
        <span class="empty-icon">💬</span>
        <strong>Your Messages</strong>
        <p>Select a conversation from the left to start chatting.</p>
      </div>
    {:else}
      <!-- Header -->
      <div class="thread-top">
        <div class="av av-sm">
          {#if selectedUser.avatar}
            <img src={fileUrl(selectedUser.avatar)} alt="" />
          {:else}
            {selectedUser.name.charAt(0).toUpperCase()}
          {/if}
        </div>
        <div>
          <div class="thread-name">{selectedUser.name}</div>
          <div class="thread-sub" class:offline={presenceText === "Offline"}>{presenceText}</div>
        </div>
      </div>

      <!-- Messages -->
      <div class="msgs">
        {#each messages as msg, i}
          {@const own = msg.senderId === currentUserId}
          {@const sameAsPrev = i > 0 && messages[i-1].senderId === msg.senderId}
          <div class="msg" class:own class:compact={sameAsPrev}>
            {#if !own && !sameAsPrev}
              <div class="av av-xs">
                {#if selectedUser.avatar}
                  <img src={fileUrl(selectedUser.avatar)} alt="" />
                {:else}
                  {selectedUser.name.charAt(0).toUpperCase()}
                {/if}
              </div>
            {:else if !own}
              <div class="av-gap"></div>
            {/if}
            <div class="msg-body">
              <div class="bubble">{msg.content}</div>
              <time>{formatTime(msg.createdAt)}</time>
            </div>
          </div>
        {/each}
        <div bind:this={messagesEnd}></div>
      </div>

      <!-- Input -->
      <div class="composer">
        <div class="composer-inner">
          <div class="emoji-wrap">
            <button class="emoji-toggle" on:click={() => showEmojiPicker = !showEmojiPicker}>😊</button>
            {#if showEmojiPicker}
              <div class="emoji-box">
                {#each EMOJIS as em}
                  <button on:click={() => addEmoji(em)}>{em}</button>
                {/each}
              </div>
            {/if}
          </div>

          <input
            class="composer-input"
            placeholder="Write a message..."
            bind:value={newMessage}
            on:keydown={handleKeydown}
          />

          <button class="send" on:click={sendMessage} aria-label="Send">
            <svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor">
              <path d="M2 21l21-9L2 3v7l15 2-15 2z"/>
            </svg>
          </button>
        </div>
      </div>
    {/if}
  </main>
</div>

<style>
  .chat-wrap {
    display: flex;
    width: 100%;
    height: calc(100vh - 82px);
    border-radius: var(--radius-md);
    overflow: hidden;
    background: var(--glass-bg);
    backdrop-filter: blur(16px);
    -webkit-backdrop-filter: blur(16px);
    border: 1px solid var(--chat-border);
    box-shadow: var(--shadow-lg);
    box-sizing: border-box;
  }

  /* ---- Conversation sidebar ---- */
  .sidebar {
    width: 260px;
    min-width: 260px;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--chat-border);
    background: var(--chat-sidebar-bg);
    box-sizing: border-box;
  }

  .sidebar-top {
    padding: 18px 16px 14px;
    border-bottom: 1px solid var(--chat-border);
  }

  .sidebar-top h2 {
    margin: 0;
    font-size: 1rem;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text);
    font-weight: 800;
  }

  .conv-list {
    flex: 1;
    overflow-y: auto;
    padding: 6px;
  }

  .hint {
    padding: 14px 12px;
    color: var(--muted);
    font-size: 13px;
    margin: 0;
    text-align: center;
    line-height: 1.5;
  }

  .conv-row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 10px 12px;
    border: 1px solid transparent;
    background: transparent;
    border-radius: 12px;
    cursor: pointer;
    text-align: left;
    transition: background 0.18s, border-color 0.18s;
  }

  .conv-row:hover {
    border-color: var(--primary-border);
    background: var(--primary-subtle);
  }

  .conv-row.active {
    border-color: var(--nav-active-border);
    background: var(--nav-active-bg);
  }

  .conv-text {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    gap: 2px;
    flex: 1;
    min-width: 0;
  }

  .conv-header {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .conv-name {
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    flex: 1;
    min-width: 0;
  }

  .conv-badge {
    background: var(--danger);
    color: #fff;
    font-size: 9px;
    font-weight: 800;
    min-width: 16px;
    height: 16px;
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 4px;
    line-height: 1;
    flex-shrink: 0;
  }

  .conv-username {
    font-size: 11px;
    color: var(--primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .conv-preview {
    font-size: 12px;
    color: var(--muted-2);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  /* ---- Avatars ---- */
  .av {
    border-radius: 50%;
    border: 1.5px solid var(--primary-border);
    background: var(--primary-subtle);
    color: var(--primary);
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .av img { width: 100%; height: 100%; object-fit: cover; }

  .av-md { width: 40px; height: 40px; font-size: 15px; }
  .av-sm { width: 34px; height: 34px; font-size: 13px; }
  .av-xs { width: 24px; height: 24px; font-size: 10px; }
  .av-gap { width: 24px; flex-shrink: 0; }

  /* ---- Thread area ---- */
  .thread {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    min-width: 0;
  }

  .empty-state {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 10px;
    color: var(--muted);
    text-align: center;
    padding: 40px;
  }

  .empty-icon { font-size: 2.8rem; }

  .empty-state strong {
    font-size: 17px;
    color: var(--text);
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }

  .empty-state p { font-size: 13px; margin: 0; line-height: 1.5; }

  .thread-top {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 18px;
    border-bottom: 1px solid var(--chat-border);
    flex-shrink: 0;
    background: var(--composer-bg);
  }

  .thread-name { font-weight: 700; font-size: 14px; color: var(--text); }

  .thread-sub {
    font-size: 11px;
    color: var(--primary);
    text-transform: uppercase;
    letter-spacing: 0.08em;
    font-weight: 600;
  }

  .thread-sub.offline { color: var(--muted-2); }

  /* ---- Messages ---- */
  .msgs {
    flex: 1;
    overflow-y: auto;
    padding: 18px 20px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    background: var(--thread-bg);
  }

  .msg {
    display: flex;
    align-items: flex-end;
    gap: 7px;
    margin-top: 10px;
  }

  .msg.compact { margin-top: 3px; }
  .msg.own { flex-direction: row-reverse; }

  .msg-body {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    max-width: 82%;
    min-width: 0;
  }

  .msg.own .msg-body { align-items: flex-end; }

  .bubble {
    background: var(--bubble-bg);
    border: 1px solid var(--bubble-border);
    color: var(--bubble-text);
    padding: 10px 14px;
    border-radius: 16px 16px 16px 4px;
    font-size: 14px;
    line-height: 1.5;
    word-break: break-word;
    overflow-wrap: anywhere;
    max-width: 100%;
  }

  .msg.own .bubble {
    background: var(--own-bubble-bg);
    border-color: var(--own-bubble-border);
    color: var(--text);
    border-radius: 16px 16px 4px 16px;
  }

  time {
    font-size: 10px;
    color: var(--muted-2);
    margin-top: 4px;
    padding: 0 4px;
  }

  /* ---- Composer ---- */
  .composer {
    padding: 12px 16px;
    border-top: 1px solid var(--chat-border);
    flex-shrink: 0;
    background: var(--composer-bg);
  }

  .composer-inner {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .emoji-wrap {
    position: relative;
    flex-shrink: 0;
  }

  .emoji-toggle {
    background: var(--primary-subtle);
    border: 1px solid var(--primary-border);
    color: var(--primary);
    font-size: 17px;
    cursor: pointer;
    padding: 7px 9px;
    border-radius: 10px;
    line-height: 1;
    transition: background 0.2s;
  }

  .emoji-toggle:hover { background: var(--nav-active-bg); }

  .emoji-box {
    position: absolute;
    bottom: 48px;
    left: 0;
    background: var(--glass-bg);
    backdrop-filter: blur(20px);
    -webkit-backdrop-filter: blur(20px);
    border: 1px solid var(--glass-border);
    border-radius: 14px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    width: 240px;
    box-shadow: var(--shadow-xl);
    z-index: 50;
    animation: rise-in 180ms ease-out;
  }

  .emoji-box button {
    background: transparent;
    border: none;
    font-size: 20px;
    cursor: pointer;
    padding: 5px;
    border-radius: 8px;
    transition: background 0.12s;
  }

  .emoji-box button:hover { background: var(--primary-subtle); }

  .composer-input {
    flex: 1;
    min-width: 0;
    border: 1.5px solid var(--input-border);
    border-radius: 12px;
    outline: none;
    font-size: 14px;
    color: var(--text);
    background: var(--input-bg);
    padding: 10px 14px;
    font-family: inherit;
    transition: border-color 0.2s, box-shadow 0.2s;
    width: 100%;
  }

  .composer-input:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .composer-input::placeholder { color: var(--placeholder); }

  .send {
    flex-shrink: 0;
    width: 40px;
    height: 40px;
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border: none;
    border-radius: 11px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: transform 0.15s, box-shadow 0.2s;
  }

  .send:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 14px var(--primary-glow);
  }

  @media (max-width: 900px) {
    .chat-wrap {
      height: calc(100vh - 72px);
      border-radius: var(--radius-sm);
    }

    .sidebar {
      width: 76px;
      min-width: 76px;
    }

    .sidebar-top {
      padding: 12px 6px;
      text-align: center;
    }

    .sidebar-top h2 { font-size: 0;  }
    .sidebar-top h2::before { content: "💬"; font-size: 1.1rem; }

    .hint, .conv-preview, .conv-name { display: none; }

    .conv-row { justify-content: center; padding: 10px 6px; }

    .msg-body { max-width: 80%; }
  }
</style>
