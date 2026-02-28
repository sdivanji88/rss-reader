export type SearchResult = {
  title: string;
  url: string;
  snippet: string;
  source: string;
};

const baseURL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export async function fetchJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${baseURL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
  });
  if (!response.ok) {
    const body = await response.text();
    throw new Error(body || response.statusText);
  }
  return (await response.json()) as T;
}
