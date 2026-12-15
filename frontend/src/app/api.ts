// Client for the Relic server's /api. The web app is served by the Relic
// binary on the user's own computer, so requests are same-origin; in
// development Vite proxies /api to the Go server (see vite.config.ts).

export type Me = { id: string; email: string };

export type LibraryStats = {
  files_archived: number;
  original_bytes: number;
  stored_bytes: number;
  saved_bytes: number;
  saved_by_duplicates: number;
  saved_by_compression: number;
  duplicate_files: number;
};

export type Stats = {
  library: LibraryStats;
  disk?: { free_bytes: number; total_bytes: number };
};

export type ShootSummary = {
  id: string;
  name: string;
  file_count: number;
  total_size: number;
  files_archived: number;
  stored_size: number;
  cover_ids: string[];
  archived_at?: string;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

/** True when no Relic server answered (for example the public demo site). */
export const isNoServer = (e: unknown) => e instanceof ApiError && e.status === 0;

export async function get<T>(path: string, signal?: AbortSignal): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api${path}`, { credentials: 'same-origin', signal, headers: { Accept: 'application/json' } });
  } catch (e) {
    if ((e as Error).name === 'AbortError') throw e;
    throw new ApiError(0, 'no_server', 'Relic server not reachable');
  }
  const type = res.headers.get('Content-Type') ?? '';
  if (!type.includes('application/json')) {
    // A static host answers /api with its own page or a 404: there is no server.
    throw new ApiError(0, 'no_server', 'Relic server not reachable');
  }
  const body = await res.json();
  if (!res.ok) {
    throw new ApiError(res.status, body?.error?.code ?? 'error', body?.error?.message ?? res.statusText);
  }
  return body as T;
}

export const thumbnailURL = (fileID: string, size: 320 | 1280 = 320) =>
  `/api/files/${encodeURIComponent(fileID)}/thumbnail?size=${size}`;
