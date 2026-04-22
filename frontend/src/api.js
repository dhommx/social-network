const API_BASE = import.meta.env.VITE_API_BASE || "http://localhost:8080/api";
const FILE_BASE = import.meta.env.VITE_FILE_BASE || "http://localhost:8080/";

export async function api(path, options = {}) {
  const res = await fetch(API_BASE + path, {
    credentials: "include",
    ...options,
  });

  // Check for 401 Unauthorized - session is invalid/expired
  if (res.status === 401) {
    // Session expired or invalid, trigger logout globally
    if (typeof window !== "undefined") {
      // Dispatch a custom event to notify the app of logout
      window.dispatchEvent(new CustomEvent("session-expired"));
    }
    const text = await res.text();
    throw new Error(text || "Session expired. Please log in again.");
  }

  if (!res.ok) {
    const text = await res.text();
    throw new Error(text);
  }

  return res.json();
}

export function fileUrl(path) {
  if (!path) return "";
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  const normalized = path.replace(/^\.?\//, "");
  return FILE_BASE + normalized;
}

