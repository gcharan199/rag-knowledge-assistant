// Typed client for the RAG backend. All network access goes through here so
// error handling and the base-URL convention live in one place.

import type {
  DocumentSummary,
  IngestResponse,
  QueryAnswer,
  HealthResponse,
} from "./types";

const API_BASE = (
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

/** ApiError carries the HTTP status so callers can branch on it if needed. */
export class ApiError extends Error {
  readonly status: number;
  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers: { "Content-Type": "application/json", ...init?.headers },
    });
  } catch {
    // A thrown fetch means the backend is unreachable (down, CORS, DNS).
    throw new ApiError(
      "Cannot reach the backend. Is the server running at " + API_BASE + "?",
      0,
    );
  }

  if (!res.ok) {
    // The backend returns { error: string } on failure; fall back to status.
    let message = `Request failed (${res.status})`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body?.error) message = body.error;
    } catch {
      /* non-JSON error body — keep the generic message */
    }
    throw new ApiError(message, res.status);
  }

  return (await res.json()) as T;
}

export const api = {
  apiBase: API_BASE,

  health(): Promise<HealthResponse> {
    return request<HealthResponse>("/api/health");
  },

  listDocuments(): Promise<{ documents: DocumentSummary[] }> {
    return request<{ documents: DocumentSummary[] }>("/api/documents");
  },

  ingest(title: string, text: string): Promise<IngestResponse> {
    return request<IngestResponse>("/api/ingest", {
      method: "POST",
      body: JSON.stringify({ title, text }),
    });
  },

  query(question: string, topK?: number): Promise<QueryAnswer> {
    return request<QueryAnswer>("/api/query", {
      method: "POST",
      body: JSON.stringify({ question, ...(topK ? { topK } : {}) }),
    });
  },
};
