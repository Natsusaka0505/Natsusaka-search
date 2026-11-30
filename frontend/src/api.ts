export type Mode = "keyword" | "synonym";
export type Strategy = "section" | "document";
export type Kind = "" | "posts" | "works";
export type Locale = "" | "zh" | "en";

export type SearchQuery = {
  q: string;
  mode: Mode;
  strategy: Strategy;
  kind: Kind;
  locale: Locale;
};

export type Hit = {
  chunk_id: string;
  doc_id: string;
  kind: Exclude<Kind, "">;
  locale: Exclude<Locale, "">;
  title: string;
  section: string;
  tags: string[] | null;
  url: string;
  source: string;
  chunk_no: number;
  excerpt: string;
  score: number;
};

type Contribution = { rank: number; score: number; rrf: number };
export type Fused = {
  result: Hit;
  lexical?: Contribution;
  vector?: Contribution;
  rrf_score: number;
};

export type IndexInfo = {
  index: string;
  strategy: Strategy;
  max_chars: number;
  model: string;
  dimensions: number;
  docs: number;
  chunks: number;
  bm25_k1: number;
  bm25_b: number;
};

export type Health = { status: "ready"; indices: Partial<Record<Strategy, IndexInfo>> };

export type LabResult = {
  index: IndexInfo;
  analyzer: string;
  tokens: { token: string; position: number }[] | null;
  lexical: Hit[];
  vector: Hit[];
  fusion: Fused[];
  vector_status: "ready" | "not_indexed" | "model_mismatch" | "unavailable";
  rank_constant: number;
  window: number;
};

export type ExplainNode = { value: number; description: string; details?: ExplainNode[] };
export type Explanation = { matched: boolean; explanation?: ExplainNode };

export const modeLabel: Record<Mode, string> = { keyword: "全文檢索", synonym: "同義詞擴展" };
export const strategyLabel: Record<Strategy, string> = { section: "依章節切塊", document: "整篇索引" };
export const kindLabel = { posts: "文章", works: "作品" } as const;
export const localeLabel = { zh: "中文", en: "英文" } as const;

export async function getAPI<T>(path: string, signal?: AbortSignal): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, { signal, headers: { Accept: "application/json" } });
  } catch (error) {
    if (signal?.aborted) throw error;
    throw new Error("連不上 Go API。請確認後端已啟動。");
  }
  if (!response.ok) {
    const payload = await response.json().catch(() => null);
    throw new Error(payload?.error ?? "API 回應失敗，請查看 Go 終端機。");
  }
  return response.json();
}

export function params(query: SearchQuery, extra: Record<string, string> = {}) {
  const values = new URLSearchParams();
  for (const [key, value] of Object.entries({ ...query, ...extra })) {
    if (value) values.set(key, value);
  }
  return values;
}
