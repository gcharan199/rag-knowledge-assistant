// Shared API types. These mirror the JSON contracts emitted by the Go backend
// (internal/api and internal/rag). Keeping them in one file makes the client a
// single source of truth for the wire format.

export interface DocumentSummary {
  id: string;
  title: string;
  chunkCount: number;
}

export interface IngestResponse {
  docId: string;
  title: string;
  chunkCount: number;
}

export interface Source {
  docTitle: string;
  chunkIndex: number;
  snippet: string;
  score: number;
}

export interface QueryAnswer {
  answer: string;
  sources: Source[];
  abstained: boolean;
}

export interface HealthResponse {
  status: string;
  chunks: number;
  docs: number;
}
