const BASE = "http://localhost:8080/api";

export async function api(path, options = {}) {
  const res = await fetch("http://localhost:8080/api" + path, {
    credentials: "include",
    ...options,
  });

  if (!res.ok) {
    const text = await res.text();
    throw new Error(text);
  }

  return res.json();
}

