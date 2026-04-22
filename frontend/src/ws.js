// Shared singleton WebSocket — only one connection per user session.
let ws = null;
const handlers = new Map();
let reconnectTimer = null;
let active = false;

function connect() {
  if (!active) return;
  ws = new WebSocket(import.meta.env.VITE_WS_URL || "ws://localhost:8080/ws");

  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data);
      handlers.forEach((fn) => fn(data));
    } catch {}
  };

  ws.onclose = () => {
    if (active) reconnectTimer = setTimeout(connect, 2000);
  };

  ws.onerror = () => ws.close();
}

export function initWS() {
  active = true;
  connect();
}

export function destroyWS() {
  active = false;
  if (reconnectTimer) clearTimeout(reconnectTimer);
  if (ws) { ws.onclose = null; ws.close(); ws = null; }
}

export function sendWS(data) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(data));
    return true;
  }
  return false;
}

// Register a message handler. Returns an unsubscribe function.
export function onWS(id, fn) {
  handlers.set(id, fn);
  return () => handlers.delete(id);
}
