import type { Image } from "@/lib/api/templates";

export interface Page<T> {
  data: T[];
  has_more: boolean;
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message.charAt(0).toUpperCase() + message.slice(1));
  }
}

export async function api<T>(
  method: string,
  path: string,
  body?: unknown,
  signal?: AbortSignal,
): Promise<T> {
  const isJson = body !== undefined && !(body instanceof FormData);
  const response = await fetch(`/v1${path}`, {
    method,
    headers: isJson ? { "Content-Type": "application/json" } : {},
    body: isJson ? JSON.stringify(body) : body,
    signal,
  });
  const data = response.status === 204 ? undefined : await response.json().catch(() => undefined);
  if (!response.ok) {
    const detail = data?.detail ?? "The server cannot be reached";
    const errors: { message: string }[] = data?.errors ?? [];
    throw new ApiError(response.status, [detail, ...errors.map((e) => e.message)].join(": "));
  }

  return data as T;
}

export function query(params: Record<string, string | number | undefined>) {
  const search = new URLSearchParams();
  for (const [name, value] of Object.entries(params)) {
    if (value) {
      search.append(name, String(value));
    }
  }

  return search.toString();
}

export function createOrUpdate<T>(path: string, id: number | undefined, body: unknown) {
  return id === undefined ? api<T>("POST", path, body) : api<T>("PUT", `${path}/${id}`, body);
}

export function upload(file: Blob) {
  const body = new FormData();
  body.set("file", file);
  return api<Image>("POST", "/images", body);
}
