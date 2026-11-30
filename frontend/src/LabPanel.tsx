import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  getAPI, modeLabel, params, strategyLabel,
  type ExplainNode, type Explanation, type Fused, type Hit, type LabResult, type SearchQuery, type Strategy,
} from "./api";

type Settings = { strategy: Strategy; window: string; constant: string };
type Ranking = "fusion" | "lexical" | "vector";

const rankings: Record<Ranking, string> = { fusion: "RRF", lexical: "BM25", vector: "kNN" };
const vectorIssues: Record<Exclude<LabResult["vector_status"], "ready">, string> = {
  not_indexed: "此索引只有文字欄位。用含向量的匯入重建後，可以查看 kNN 與 RRF。",
  model_mismatch: "後端模型或向量維度與此索引不同。請使用匯入時的模型設定。",
  unavailable: "目前無法取得向量候選。請確認本機 embedding 服務已啟動，再重跑評分。",
};

const format = (value: number, decimals = 4) => value.toFixed(decimals);

function ExplainTree({ node, depth = 0 }: { node: ExplainNode; depth?: number }) {
  const title = <><code>{format(node.value, 6)}</code> {node.description}</>;
  if (!node.details?.length) return <li>{title}</li>;
  return (
    <li>
      <details open={depth < 2}>
        <summary>{title}</summary>
        <ul>{node.details.map((child, i) => <ExplainTree key={i} node={child} depth={depth + 1} />)}</ul>
      </details>
    </li>
  );
}

function CandidateName({ hit, onSelect }: { hit: Hit; onSelect: () => void }) {
  return (
    <button type="button" className="candidate-link" onClick={onSelect}>
      <span>{hit.title}</span>
      {hit.section && <small>{hit.section}</small>}
    </button>
  );
}

function FusedTable({ rows, onSelect }: { rows: Fused[]; onSelect: (hit: Hit) => void }) {
  return (
    <table className="rank-table">
      <thead><tr><th>候選</th><th>BM25</th><th>kNN</th><th>RRF</th></tr></thead>
      <tbody>{rows.map((row, i) => (
        <tr key={row.result.chunk_id}>
          <th scope="row"><span className="cell-rank">#{i + 1}</span><CandidateName hit={row.result} onSelect={() => onSelect(row.result)} /></th>
          <td>{row.lexical ? <><code>#{row.lexical.rank}</code><small>+{format(row.lexical.rrf)}</small></> : "—"}</td>
          <td>{row.vector ? <><code>#{row.vector.rank}</code><small>+{format(row.vector.rrf)}</small></> : "—"}</td>
          <td><strong>{format(row.rrf_score)}</strong></td>
        </tr>
      ))}</tbody>
    </table>
  );
}

function CandidateTable({ hits, onSelect }: { hits: Hit[]; onSelect: (hit: Hit) => void }) {
  return (
    <table className="rank-table single">
      <thead><tr><th>候選</th><th>原始分數</th></tr></thead>
      <tbody>{hits.map((hit, i) => (
        <tr key={hit.chunk_id}>
          <th scope="row"><span className="cell-rank">#{i + 1}</span><CandidateName hit={hit} onSelect={() => onSelect(hit)} /></th>
          <td><code>{format(hit.score)}</code></td>
        </tr>
      ))}</tbody>
    </table>
  );
}

export function LabPanel({ query, onClose }: { query: SearchQuery; onClose: () => void }) {
  const initial = { strategy: query.strategy, window: "", constant: "" };
  const [draft, setDraft] = useState<Settings>(initial);
  const [applied, setApplied] = useState<Settings>(initial);
  const [data, setData] = useState<LabResult | null>(null);
  const [error, setError] = useState("");
  const [ranking, setRanking] = useState<Ranking>("fusion");
  const [selected, setSelected] = useState<Hit | null>(null);
  const [detail, setDetail] = useState<Explanation | null>(null);
  const [explainError, setExplainError] = useState("");
  const panel = useRef<HTMLElement>(null);
  const detailPanel = useRef<HTMLElement>(null);

  useEffect(() => {
    if (window.matchMedia("(max-width: 1100px)").matches) {
      panel.current?.scrollIntoView({ behavior: "instant", block: "start" });
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    const values = params({ ...query, strategy: applied.strategy }, {
      window: applied.window, rank_constant: applied.constant,
    });
    setData(null);
    setError("");
    setSelected(null);
    getAPI<LabResult>("/api/lab?" + values, controller.signal)
      .then((next) => {
        if (controller.signal.aborted) return;
        setData(next);
        setDraft((current) => ({
          ...current,
          window: current.window || String(next.window),
          constant: current.constant || String(next.rank_constant),
        }));
      })
      .catch((err: Error) => { if (!controller.signal.aborted) setError(err.message); });
    return () => controller.abort();
  }, [query, applied]);

  useEffect(() => {
    if (!selected || !data) return;
    const controller = new AbortController();
    const values = params({ ...query, strategy: data.index.strategy }, { id: selected.chunk_id, index: data.index.index });
    setDetail(null);
    setExplainError("");
    detailPanel.current?.scrollIntoView({ behavior: "instant", block: "nearest" });
    getAPI<Explanation>("/api/explain?" + values, controller.signal)
      .then((next) => { if (!controller.signal.aborted) setDetail(next); })
      .catch((err: Error) => { if (!controller.signal.aborted) setExplainError(err.message); });
    return () => controller.abort();
  }, [query, data, selected]);

  function rerun(event: FormEvent) {
    event.preventDefault();
    setApplied({ ...draft });
  }

  const loading = !data && !error;
  const shownRanking = data?.vector_status === "ready" ? ranking : "lexical";

  return (
    <aside className="lab" ref={panel} aria-labelledby="lab-heading" onKeyDown={(event) => {
      if (event.key === "Escape") onClose();
    }}>
      <div className="lab-heading">
        <h2 id="lab-heading">評分明細</h2>
        <button type="button" className="button subtle" onClick={onClose}>關閉</button>
      </div>
      <p className="lab-query">{query.q} <span>· {modeLabel[query.mode]}</span></p>
      <form className="lab-controls" onSubmit={rerun}>
        <label className="field strategy-field">索引策略
          <select value={draft.strategy} onChange={(event) => setDraft({ ...draft, strategy: event.target.value as Strategy })}>
            {Object.entries(strategyLabel).map(([value, label]) => <option value={value} key={value}>{label}</option>)}
          </select>
        </label>
        <label className="field">每路候選數
          <input type="number" min={1} max={30} placeholder="伺服器預設" value={draft.window}
            onChange={(event) => setDraft({ ...draft, window: event.target.value })} />
        </label>
        <label className="field"><span>RRF 常數</span>
          <input type="number" min={1} max={1000} placeholder="伺服器預設" value={draft.constant}
            onChange={(event) => setDraft({ ...draft, constant: event.target.value })} />
        </label>
        <button type="submit" className="button subtle" disabled={loading}>重跑評分</button>
      </form>

      {loading && <p className="answer-status" role="status">正在取得原始候選和評分…</p>}
      {error && <p role="alert" className="error-message">{error}</p>}
      {data && (
        <>
          <p className="formula">
            {data.index.chunks} 個搜尋單位 · BM25 <code>k1={data.index.bm25_k1} · b={data.index.bm25_b}</code>
          </p>
          <section className="tokens">
            <h3>查詢分詞 <code>{data.analyzer}</code></h3>
            <ul>{(data.tokens ?? []).map((item, i) => <li key={i}>
              <code>{item.token}</code> <small aria-label={"位置 " + item.position}>{item.position}</small>
            </li>)}</ul>
            {!data.tokens?.length && <p className="answer-status">查詢沒有可索引的詞。</p>}
          </section>
          {data.vector_status !== "ready" && <p className="lab-notice">{vectorIssues[data.vector_status]}</p>}
          <div className="ranking-tabs" role="group" aria-label="候選排名">
            {(Object.keys(rankings) as Ranking[]).map((value) => <button
              type="button" key={value} aria-pressed={shownRanking === value}
              disabled={value !== "lexical" && data.vector_status !== "ready"}
              onClick={() => setRanking(value)}
            >{rankings[value]}</button>)}
          </div>
          <div className="rank-scroll">
            {shownRanking === "fusion"
              ? <FusedTable rows={data.fusion} onSelect={setSelected} />
              : <CandidateTable hits={data[shownRanking]} onSelect={setSelected} />}
          </div>
          {(shownRanking === "fusion" ? data.fusion : data[shownRanking]).length === 0 &&
            <p className="answer-status">這一路沒有符合條件的候選。</p>}
          {shownRanking === "fusion" && <p className="formula">每路加分 <code>1 / ({data.rank_constant} + 名次)</code> · 取前 {data.window} 筆</p>}
          {selected && (
            <section className="explanation" ref={detailPanel} aria-label="BM25 評分解釋">
              <h3>BM25 評分解釋</h3>
              <p>{selected.title} · chunk {selected.chunk_no}</p>
              <code className="source-file">{selected.source}</code>
              {explainError && <p role="alert" className="error-message">{explainError}</p>}
              {!detail && !explainError && <p className="answer-status" role="status">正在讀取 _explain…</p>}
              {detail && !detail.matched && <p className="answer-status">這個 chunk 沒有命中目前的全文查詢。</p>}
              {detail?.explanation && <ul className="explain-tree"><ExplainTree node={detail.explanation} /></ul>}
            </section>
          )}
        </>
      )}
    </aside>
  );
}
