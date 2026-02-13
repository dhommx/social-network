const BASE = "http://localhost:8080/api";

export async function api(path, options = {}) {
  const res = await fetch(BASE + path, {
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    ...options,
  });

  return res.json();
}
