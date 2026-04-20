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
    --chat-frame-border: #1b3249;
    display: flex;
    width: 100%;
    height: calc(100vh - 78px);
    border-radius: var(--radius-md);
    overflow: hidden;
    background: var(--glass-bg);
    border: 1px solid var(--chat-frame-border);
    box-shadow: var(--shadow-lg);
    box-sizing: border-box;
  }

  .sidebar {
    width: 260px;
    min-width: 260px;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--chat-frame-border);
    background: rgba(10, 16, 27, 0.82);
    box-sizing: border-box;
  }

  .sidebar-top {
    padding: 18px;
    border-bottom: 1px solid #1b3249;
  }

  .sidebar-top h2 {
    margin: 0;
    font-size: 1.2rem;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #E6EDF3;
  }

  .conv-list {
    flex: 1;
    overflow-y: auto;
    padding: 6px;
  }

  .hint {
    padding: 12px;
    color: var(--muted);
    font-size: 13px;
    margin: 0;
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
    transition: all 0.2s;
  }

  .conv-row:hover {
    border-color: #254862;
    background: rgba(59, 130, 246, 0.08);
  }

  .conv-row.active {
    border-color: rgba(59, 130, 246, 0.42);
    background: rgba(59, 130, 246, 0.14);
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
    font-size: 14px;
    font-weight: 700;
    color: #e4f2ff;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    flex: 1;
    min-width: 0;
  }

  .conv-badge {
    background: #ef4444;
    color: #fff;
    font-size: 10px;
    font-weight: 700;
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

  .conv-preview {
    font-size: 12px;
    color: var(--muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .av {
    border-radius: 50%;
    border: 1px solid rgba(59, 130, 246, 0.4);
    background: rgba(59, 130, 246, 0.12);
    color: var(--text);
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }

  .av img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .av-md { width: 42px; height: 42px; font-size: 16px; }
  .av-sm { width: 36px; height: 36px; font-size: 14px; }
  .av-xs { width: 24px; height: 24px; font-size: 10px; }
  .av-gap { width: 24px; flex-shrink: 0; }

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
    gap: 8px;
    color: var(--muted);
    text-align: center;
    padding: 40px;
  }

  .empty-icon {
    font-size: 3rem;
  }

  .empty-state strong {
    font-size: 18px;
    color: #E6EDF3;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .empty-state p {
    font-size: 13px;
    margin: 0;
  }

  .thread-top {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 18px;
    border-bottom: 1px solid #1b3249;
    flex-shrink: 0;
    background: rgba(12, 19, 30, 0.9);
  }

  .thread-name {
    font-weight: 700;
    font-size: 14px;
    color: #e6f3ff;
  }

  .thread-sub {
    font-size: 11px;
    color: var(--primary);
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .thread-sub.offline {
    color: #8a98a8;
  }

  .msgs {
    flex: 1;
    overflow-y: auto;
    padding: 18px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    background:
      radial-gradient(55rem 24rem at 0% -10%, rgba(16, 116, 131, 0.15) 0%, transparent 60%),
      radial-gradient(52rem 20rem at 100% -12%, rgba(34, 120, 168, 0.12) 0%, transparent 58%),
      linear-gradient(180deg, rgba(9, 15, 24, 0.95), rgba(7, 12, 20, 0.95));
  }

  .msg {
    display: flex;
    align-items: flex-end;
    gap: 7px;
    margin-top: 10px;
  }

  .msg.compact {
    margin-top: 3px;
  }

  .msg.own {
    flex-direction: row-reverse;
  }

  .msg-body {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    max-width: 85%;
    min-width: 0;
  }

  .msg.own .msg-body {
    align-items: flex-end;
  }

  .bubble {
    background: #101d2d;
    border: 1px solid #24445c;
    color: #d7e9f8;
    padding: 10px 14px;
    border-radius: 16px 16px 16px 5px;
    font-size: 14px;
    line-height: 1.5;
    word-break: break-word;
    max-width: 100%;
  }

  .msg.own .bubble {
    background: rgba(59, 130, 246, 0.16);
    border-color: rgba(59, 130, 246, 0.4);
    color: var(--text);
    border-radius: 16px 16px 5px 16px;
  }

  time {
    font-size: 10px;
    color: #7593ad;
    margin-top: 3px;
    padding: 0 4px;
  }

  .composer {
    padding: 12px 16px;
    border-top: 1px solid #1b3249;
    flex-shrink: 0;
    background: rgba(12, 19, 30, 0.92);
  }

  .composer-inner {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .emoji-wrap {
    position: relative;
    flex-shrink: 0;
  }

  .emoji-toggle {
    background: rgba(59, 130, 246, 0.1);
    border: 1px solid #24445c;
    color: var(--primary);
    font-size: 18px;
    cursor: pointer;
    padding: 7px 8px;
    border-radius: 10px;
    line-height: 1;
    transition: background 0.2s;
  }

  .emoji-toggle:hover {
    background: rgba(59, 130, 246, 0.18);
  }

  .emoji-box {
    position: absolute;
    bottom: 46px;
    left: 0;
    background: #0e1928;
    border: 1px solid #24445c;
    border-radius: 12px;
    padding: 8px;
    display: flex;
    flex-wrap: wrap;
    width: 240px;
    box-shadow: var(--shadow-lg);
    z-index: 50;
  }

  .emoji-box button {
    background: transparent;
    border: none;
    font-size: 20px;
    cursor: pointer;
    padding: 4px;
    border-radius: 8px;
    transition: background 0.1s;
  }

  .emoji-box button:hover {
    background: rgba(59, 130, 246, 0.12);
  }

  .composer-input {
    flex: 1;
    min-width: 0;
    border: 1px solid #24445c;
    border-radius: 10px;
    outline: none;
    font-size: 14px;
    color: #E6EDF3;
    background: #0F141B;
    padding: 11px 12px;
    transition: border-color 0.15s;
  }

  .composer-input:focus {
    border-color: var(--primary);
    box-shadow: var(--focus-ring);
  }

  .composer-input::placeholder {
    color: #708ea9;
  }

  .send {
    flex-shrink: 0;
    width: 42px;
    height: 42px;
    background: linear-gradient(90deg, var(--primary-strong), var(--primary));
    color: #032423;
    border: none;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: transform 0.15s, box-shadow 0.2s;
  }

  .send:hover {
    transform: translateY(-1px);
    box-shadow: 0 0 12px var(--primary-glow);
  }

  @media (max-width: 900px) {
    .chat-wrap {
      height: calc(100vh - 70px);
      border-radius: 0;
    }

    .sidebar {
      width: 86px;
      min-width: 86px;
    }

    .sidebar-top {
      padding: 14px 8px;
      text-align: center;
    }

    .sidebar-top h2 {
      font-size: 0.7rem;
      letter-spacing: 0.05em;
    }

    .hint,
    .conv-preview,
    .conv-name {
      display: none;
    }

    .conv-row {
      justify-content: center;
      padding: 10px 6px;
    }

    .msg-body {
      max-width: 82%;
    }
  }
</style>
