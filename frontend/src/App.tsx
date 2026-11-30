import { Fragment, useEffect, useRef, useState, type FormEvent } from "react";
import {
  getAPI, kindLabel, localeLabel, modeLabel, params, strategyLabel,
  type Health, type Hit, type Kind, type Locale, type Mode, type SearchQuery, type Strategy,
} from "./api";
import { LabPanel } from "./LabPanel";

type Message = {
  id: number;
  query: SearchQuery;
  state: "pending" | "done" | "error";
  results?: Hit[];
  error?: string;
};

const examples: { query: string; caption: string; mode: Mode }[] = [
  { query: "Docker image", caption: "容器映像與部署", mode: "keyword" },
  { query: "VCS", caption: "從縮寫找到版本控制", mode: "synonym" },
  { query: "看板管理", caption: "探索作品", mode: "keyword" },
];

function Excerpt({ text }: { text: string }) {
  const parts = text.split(/(\uE000[^\uE001]*\uE001)/g);
  return <>{parts.map((value, i) => value.startsWith("\uE000") && value.endsWith("\uE001")
    ? <mark key={i}>{value.slice(1, -1)}</mark>
    : <Fragment key={i}>{value}</Fragment>)}</>;
}

function ResultCard({ hit, rank }: { hit: Hit; rank: number }) {
  return (
    <article className="result-card">
      <span className="result-rank" aria-label={"第 " + rank + " 名"}>{String(rank).padStart(2, "0")}</span>
      <div className="result-body">
        <div className="result-meta">
          <span className={"type-tag " + hit.kind}>{kindLabel[hit.kind]}</span>
          <span>{localeLabel[hit.locale]}</span>
        </div>
        <h3><a href={hit.url} target="_blank" rel="noopener noreferrer">{hit.title}</a></h3>
        {hit.section && <p className="result-section">{hit.section}</p>}
        <p className="excerpt"><Excerpt text={hit.excerpt} /></p>
      </div>
    </article>
  );
}

export function App() {
  const [health, setHealth] = useState<Health | null>(null);
  const [healthError, setHealthError] = useState(false);
  const [healthAttempt, setHealthAttempt] = useState(0);
  const [draft, setDraft] = useState("");
  const [mode, setMode] = useState<Mode>("keyword");
  const [strategy, setStrategy] = useState<Strategy>("section");
  const [kind, setKind] = useState<Kind>("");
  const [locale, setLocale] = useState<Locale>("");
  const [messages, setMessages] = useState<Message[]>([]);
  const [inspecting, setInspecting] = useState<Message | null>(null);
  const request = useRef<AbortController | null>(null);
  const nextID = useRef(1);
  const historyEnd = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLTextAreaElement>(null);
  const pending = messages.at(-1)?.state === "pending";

  useEffect(() => {
    const controller = new AbortController();
    getAPI<Health>("/api/health", controller.signal).then((state) => {
      setHealth(state);
      setHealthError(false);
    }).catch(() => {
      if (!controller.signal.aborted) {
        setHealth(null);
        setHealthError(true);
      }
    });
    return () => controller.abort();
  }, [healthAttempt]);

  useEffect(() => () => request.current?.abort(), []);

  useEffect(() => {
    historyEnd.current?.scrollIntoView({ behavior: "instant", block: "end" });
  }, [messages.length]);

  async function submit(value: string, selectedMode = mode) {
    const q = value.trim();
    if (!q || request.current) return;
    const query = { q, mode: selectedMode, strategy, kind, locale };
    const id = nextID.current++;
    const controller = new AbortController();
    request.current = controller;
    setDraft("");
    setMessages((items) => [...items, { id, query, state: "pending" }]);
    try {
      const data = await getAPI<{ results: Hit[] }>("/api/search?" + params(query), controller.signal);
      if (!controller.signal.aborted) {
        setMessages((items) => items.map((message) => message.id === id
          ? { ...message, state: "done", results: data.results } : message));
      }
    } catch (error) {
      if (!controller.signal.aborted) {
        setMessages((items) => items.map((message) => message.id === id
          ? { ...message, state: "error", error: (error as Error).message } : message));
      }
    } finally {
      if (request.current === controller) request.current = null;
    }
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    void submit(draft);
  }

  const availableIndex = health?.indices[strategy];

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true"><span /></span>
          <span>Natsusaka <b>Search</b></span>
        </div>
        <div className="topbar-actions">
          <span className="service-status"><span className={health ? "status-dot online" : "status-dot"} />{
            health ? "Elasticsearch 已連線" : healthError ? "Elasticsearch 未連線" : "正在確認連線"
          }</span>
          <a className="button subtle docs-link" href="/docs/" target="_blank" rel="noopener noreferrer">Swagger API</a>
        </div>
      </header>

      <div className={"layout" + (inspecting ? " with-lab" : "")}>
        <aside className="sidebar" aria-label="搜尋設定">
          <button className="button new-search" disabled={pending} onClick={() => {
            setMessages([]);
            setInspecting(null);
            input.current?.focus();
          }}>
            <span aria-hidden="true">＋</span> 新查詢
          </button>
          <div className="settings">
            <h2>搜尋設定</h2>
            <label className="field">內容
              <select value={kind} onChange={(e) => setKind(e.target.value as Kind)}>
                <option value="">所有內容</option>
                <option value="posts">文章</option>
                <option value="works">作品</option>
              </select>
            </label>
            <label className="field">語言
              <select value={locale} onChange={(e) => setLocale(e.target.value as Locale)}>
                <option value="">所有語言</option>
                <option value="zh">中文</option>
                <option value="en">英文</option>
              </select>
            </label>
            <label className="field">索引策略
              <select value={strategy} onChange={(e) => setStrategy(e.target.value as Strategy)}>
                <option value="section">依章節切塊</option>
                <option value="document">整篇索引</option>
              </select>
            </label>
          </div>
          <div className="sidebar-footer">
            {availableIndex && <p className="index-count"><strong>{availableIndex.docs}</strong> 份文件 <span>·</span> <strong>{availableIndex.chunks}</strong> 個搜尋單位</p>}
            {health && !availableIndex && <p>{strategyLabel[strategy]}尚未匯入</p>}
            {healthError && <button className="button text-button" onClick={() => setHealthAttempt((attempt) => attempt + 1)}>重新檢查連線</button>}
          </div>
        </aside>

        <main className="workspace">
          <div className="history" aria-label="查詢紀錄">
            <div className="history-inner">
              {messages.length === 0 && (
                <section className="welcome">
                  <p className="welcome-kicker">NATSUSAKA BLOG</p>
                  <h1>從文章與作品<br className="hero-break" />找你需要的內容</h1>
                  <div className="examples" aria-label="範例查詢">
                    {examples.map((example) => (
                      <button type="button" className="example" key={example.query} onClick={() => {
                        setMode(example.mode);
                        void submit(example.query, example.mode);
                      }}>
                        <strong>{example.query}</strong>
                        <span>{example.caption}</span>
                      </button>
                    ))}
                  </div>
                </section>
              )}
              {messages.map((message) => (
                <section className="exchange" key={message.id} aria-label={"查詢 " + message.query.q}>
                  <div className="user-message">
                    <p>{message.query.q}</p>
                    <span>{modeLabel[message.query.mode]} · {strategyLabel[message.query.strategy]}</span>
                  </div>
                  <div className="answer" aria-live="polite">
                    {message.state === "pending" && <p className="answer-status">搜尋中…</p>}
                    {message.state === "error" && <p role="alert" className="error-message">{message.error}</p>}
                    {message.state === "done" && (
                      <>
                        <div className="answer-header">
                          <h2>{message.results!.length ? message.results!.length + " 筆搜尋結果" : "沒有符合的結果"}</h2>
                          <button type="button" className="button subtle inspect-button" aria-expanded={inspecting?.id === message.id}
                            onClick={() => setInspecting((open) => open?.id === message.id ? null : message)}>評分明細</button>
                        </div>
                        <div className="results">
                          {message.results!.map((hit, i) => <ResultCard key={hit.chunk_id} rank={i + 1} hit={hit} />)}
                        </div>
                        {!message.results!.length && <p className="answer-status">可換個關鍵字、調整篩選，或試試同義詞擴展。</p>}
                      </>
                    )}
                  </div>
                </section>
              ))}
              <div ref={historyEnd} />
            </div>
          </div>

          <div className="composer-wrap">
            <form className="composer" onSubmit={onSubmit}>
              <div className="mode-switch" role="group" aria-label="搜尋模式">
                {(Object.keys(modeLabel) as Mode[]).map((value) => <button
                  type="button" key={value} aria-pressed={mode === value} onClick={() => setMode(value)}
                >{modeLabel[value]}</button>)}
              </div>
              <div className="composer-row">
                <label className="sr-only" htmlFor="search-query">輸入關鍵字</label>
                <textarea id="search-query" ref={input} rows={2} maxLength={300} value={draft}
                  placeholder="輸入關鍵字、技術名詞或作品名稱"
                  onChange={(event) => setDraft(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing && event.keyCode !== 229) {
                      event.preventDefault();
                      void submit(draft);
                    }
                  }} />
                <button className="button primary" type="submit" disabled={!draft.trim() || pending}>搜尋</button>
              </div>
            </form>
          </div>
        </main>

        {inspecting && <LabPanel key={inspecting.id} query={inspecting.query} onClose={() => setInspecting(null)} />}
      </div>
    </div>
  );
}
