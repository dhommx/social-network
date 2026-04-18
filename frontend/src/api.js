const API_BASE = "http://localhost:8080/api";
const FILE_BASE = "http://localhost:8080/";

export async function api(path, options = {}) {
  const res = await fetch(API_BASE + path, {
    credentials: "include",
    ...options,
  });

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

