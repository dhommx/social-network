<script>
  import { onMount, onDestroy } from "svelte";
  import { api } from "../api";

  const EMOJIS = ["😀","😂","😍","🥰","😎","😭","😅","🤔","😱","🥳","❤️","👍","🔥","✨","🎉","😢","😡","🤣","😊","💪"];

  let conversations = [];
  let selectedUser = null;
  let messages = [];
  let newMessage = "";
  let showEmojiPicker = false;
  let ws = null;
  let destroyed = false;
  let messagesEnd;
  let currentUserId = null;

  onMount(async () => {
    const me = await api("/me").catch(() => null);
    if (me) currentUserId = me.id;
    await loadConversations();
    connectWS();
  });

  onDestroy(() => {
    destroyed = true;
    if (ws) { ws.onclose = null; ws.close(); }
  });

  function connectWS() {
    ws = new WebSocket("ws://localhost:8080/ws");
    ws.onmessage = (e) => {
      const data = JSON.parse(e.data);
      if (data.type === "direct_message") {
        if (selectedUser && (data.senderId === selectedUser.userId || data.receiverId === selectedUser.userId)) {
          messages = [...messages, data];
          scrollToBottom();
        }
        loadConversations();
      }
    };
    ws.onclose = () => { if (!destroyed) setTimeout(connectWS, 2000); };
  }

  async function loadConversations() {
    const res = await api("/dm-conversations").catch(() => []);
    conversations = Array.isArray(res) ? res : [];
  }

  async function openConversation(user) {
    selectedUser = user;
    showEmojiPicker = false;
    const res = await api(`/dm-messages?userId=${user.userId}`).catch(() => []);
    messages = Array.isArray(res) ? res : [];
    scrollToBottom();
  }

  function sendMessage() {
    if (!newMessage.trim() || !ws || ws.readyState !== WebSocket.OPEN || !selectedUser) return;
    ws.send(JSON.stringify({ type: "direct_message", receiverId: selectedUser.userId, content: newMessage }));
    newMessage = "";
    showEmojiPicker = false;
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
              <img src="http://localhost:8080/uploads/{conv.avatar}" alt="" />
            {:else}
              {conv.name.charAt(0).toUpperCase()}
            {/if}
          </div>
          <div class="conv-text">
            <span class="conv-name">{conv.name}</span>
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
            <img src="http://localhost:8080/uploads/{selectedUser.avatar}" alt="" />
          {:else}
            {selectedUser.name.charAt(0).toUpperCase()}
          {/if}
        </div>
        <div>
          <div class="thread-name">{selectedUser.name}</div>
          <div class="thread-sub">Active now</div>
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
                  <img src="http://localhost:8080/uploads/{selectedUser.avatar}" alt="" />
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
  /* ── Layout ── */
  .chat-wrap {
    display: flex;
    width: 100%;
    height: calc(100vh - 76px);
    border-radius: 14px;
    overflow: hidden;
    background: #fff;
    border: 1px solid #e2e8f0;
    box-shadow: 0 2px 20px rgba(0,0,0,0.06);
  }

  /* ── Sidebar ── */
  .sidebar {
    width: 280px;
    min-width: 280px;
    display: flex;
    flex-direction: column;
    border-right: 1px solid #e2e8f0;
    background: #f8fafc;
  }
  .sidebar-top {
    padding: 18px 18px 14px;
    border-bottom: 1px solid #e2e8f0;
  }
  .sidebar-top h2 {
    margin: 0;
    font-size: 1.15rem;
    font-weight: 800;
    color: #1a202c;
  }
  .conv-list {
    flex: 1;
    overflow-y: auto;
    padding: 6px 0;
  }
  .hint {
    padding: 14px 18px;
    color: #94a3b8;
    font-size: 13px;
    margin: 0;
  }
  .conv-row {
    display: flex;
    align-items: center;
    gap: 11px;
    width: 100%;
    padding: 11px 18px;
    background: none;
    border: none;
    cursor: pointer;
    text-align: left;
    transition: background 0.12s;
  }
  .conv-row:hover { background: #f0f4f8; }
  .conv-row.active { background: #e8f4fd; }
  .conv-text {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    gap: 2px;
    flex: 1;
    min-width: 0;
  }
  .conv-name {
    font-size: 14px;
    font-weight: 600;
    color: #1a202c;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .conv-preview {
    font-size: 12px;
    color: #94a3b8;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  /* ── Avatars ── */
  .av {
    border-radius: 50%;
    background: linear-gradient(135deg, #3b82f6, #1d4ed8);
    color: #fff;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    overflow: hidden;
  }
  .av img { width: 100%; height: 100%; object-fit: cover; }
  .av-md { width: 44px; height: 44px; font-size: 17px; }
  .av-sm { width: 38px; height: 38px; font-size: 15px; }
  .av-xs { width: 26px; height: 26px; font-size: 11px; }
  .av-gap { width: 26px; flex-shrink: 0; }

  /* ── Thread ── */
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
    color: #64748b;
    text-align: center;
    padding: 40px;
  }
  .empty-icon { font-size: 3.5rem; }
  .empty-state strong { font-size: 17px; color: #1a202c; }
  .empty-state p { font-size: 13px; margin: 0; }

  .thread-top {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 20px;
    border-bottom: 1px solid #e2e8f0;
    flex-shrink: 0;
    background: #fff;
  }
  .thread-name { font-weight: 700; font-size: 15px; color: #1a202c; }
  .thread-sub { font-size: 12px; color: #22c55e; font-weight: 500; }

  /* ── Messages ── */
  .msgs {
    flex: 1;
    overflow-y: auto;
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 4px;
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
    max-width: 65%;
    min-width: 0;
  }
  .msg.own .msg-body { align-items: flex-end; }

  .bubble {
    background: #f1f5f9;
    color: #1a202c;
    padding: 10px 15px;
    border-radius: 18px 18px 18px 5px;
    font-size: 14.5px;
    line-height: 1.5;
    word-break: break-word;
    max-width: 100%;
  }
  .msg.own .bubble {
    background: #2563eb;
    color: #fff;
    border-radius: 18px 18px 5px 18px;
  }
  time {
    font-size: 11px;
    color: #94a3b8;
    margin-top: 3px;
    padding: 0 4px;
  }

  /* ── Composer ── */
  .composer {
    padding: 14px 20px 18px;
    border-top: 1px solid #e2e8f0;
    flex-shrink: 0;
    background: #fff;
  }
  .composer-inner {
    display: flex;
    align-items: center;
    gap: 12px;
    border: none;
    padding: 0;
    background: transparent;
  }

  .emoji-wrap { position: relative; flex-shrink: 0; }
  .emoji-toggle {
    background: none;
    border: none;
    font-size: 22px;
    cursor: pointer;
    padding: 2px 4px;
    border-radius: 8px;
    transition: background 0.12s;
    line-height: 1;
  }
  .emoji-toggle:hover { background: #f1f5f9; }
  .emoji-box {
    position: absolute;
    bottom: 46px;
    left: 0;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 14px;
    padding: 10px;
    display: flex;
    flex-wrap: wrap;
    width: 250px;
    box-shadow: 0 8px 30px rgba(0,0,0,0.12);
    z-index: 50;
  }
  .emoji-box button {
    background: none;
    border: none;
    font-size: 22px;
    cursor: pointer;
    padding: 5px;
    border-radius: 8px;
    transition: background 0.1s;
  }
  .emoji-box button:hover { background: #f1f5f9; }

  .composer-input {
    flex: 1;
    min-width: 0;
    border: 1.5px solid #e2e8f0;
    border-radius: 12px;
    outline: none;
    font-size: 15px;
    color: #1a202c;
    background: #f8fafc;
    padding: 12px 16px;
    transition: border-color 0.15s, background 0.15s;
  }
  .composer-input:focus {
    border-color: #2563eb;
    background: #fff;
  }
  .composer-input::placeholder { color: #94a3b8; }

  .send {
    flex-shrink: 0;
    width: 46px;
    height: 46px;
    background: #2563eb;
    color: #fff;
    border: none;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.15s, transform 0.1s;
  }
  .send:hover { background: #1d4ed8; transform: scale(1.05); }
</style>
