import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import type { Session } from './auth-api';
import { CaptureDialog } from './capture-dialog';
import { getItem, getReceipt, searchKnowledge, type Receipt, type SearchResult } from './workspace-api';
import { useResource } from './use-resource';

type Page = 'Library' | 'Inbox' | 'Receipt lookup';
type ViewProps = { onUnauthorized: () => void };

type WorkspaceProps = ViewProps & {
  session: Session;
  signingOut: boolean;
  message: string;
  onSignOut: () => void;
  focusOnEntry: boolean;
};

const pages: Page[] = ['Library', 'Inbox', 'Receipt lookup'];

export function Workspace({ session, signingOut, message, onSignOut, onUnauthorized, focusOnEntry }: WorkspaceProps) {
  const [page, setPage] = useState<Page>('Library');
  const [captureOpen, setCaptureOpen] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const focusHeading = useRef(focusOnEntry);

  useEffect(() => {
    if (!focusHeading.current) return;
    heading.current?.focus();
    focusHeading.current = false;
  }, [page]);

  return (
    <div className="workspace">
      <a className="skip-link" href="#workspace-content">Skip to content</a>
      <header className="workspace-header">
        <span className="brand">pvo<span>.</span></span>
        <div className="workspace-actions">
          <button type="button" onClick={() => setCaptureOpen(true)}>New capture</button>
          <button type="button" className="secondary" onClick={onSignOut} disabled={signingOut}>
            {signingOut ? 'Signing out…' : 'Sign out'}
          </button>
        </div>
      </header>
      <nav className="workspace-nav" aria-label="Workspace">
        {pages.map(view => (
          <button
            key={view}
            type="button"
            aria-current={view === page ? 'page' : undefined}
            onClick={() => {
              if (view === page) return;
              focusHeading.current = true;
              setPage(view);
            }}
          >
            {view}
          </button>
        ))}
      </nav>
      <main id="workspace-content" className="workspace-content" tabIndex={-1}>
        <h1 ref={heading} tabIndex={-1}>{page}</h1>
        <p role="alert" className="message">{message}</p>
        {page === 'Receipt lookup'
          ? <ReceiptLookup onUnauthorized={onUnauthorized} />
          : <KnowledgeView key={page} inbox={page === 'Inbox'} csrf={session.csrfToken} onUnauthorized={onUnauthorized} />}
      </main>
      <CaptureDialog open={captureOpen} onClose={() => setCaptureOpen(false)} onUnauthorized={onUnauthorized} />
    </div>
  );
}

function KnowledgeView({ inbox, csrf, onUnauthorized }: ViewProps & { inbox: boolean; csrf: string }) {
  const [query, setQuery] = useState('');
  const [request, setRequest] = useState<{ query: string; cursor?: string }>({ query: '' });
  const [cursorHistory, setCursorHistory] = useState<(string | undefined)[]>([]);
  const [selected, setSelected] = useState<SearchResult['items'][number]['item'] | null>(null);
  const restoreFocus = useRef<HTMLButtonElement | null>(null);
  const load = useCallback((signal: AbortSignal) => searchKnowledge({
    ...request,
    mode: 'all',
    scope: 'active',
    limit: 25,
    enrichmentFilter: inbox ? 'without_meaning' : 'any',
  }, csrf, signal), [request, inbox, csrf]);
  const { resource, retry } = useResource(load, onUnauthorized);

  useEffect(() => {
    if (selected || !restoreFocus.current) return;
    restoreFocus.current.focus();
    restoreFocus.current = null;
  }, [selected]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setCursorHistory([]);
    setRequest({ query: query.trim() });
  }

  return (
    <>
      <div hidden={selected !== null}>
        {inbox && <p className="description">Expressions without a meaning yet.</p>}
        <form className="search-form" onSubmit={submit}>
          <label htmlFor="knowledge-query">{inbox ? 'Search Inbox' : 'Search Library'}</label>
          <div className="input-actions">
            <input id="knowledge-query" type="search" value={query} maxLength={4096}
              onChange={event => setQuery(event.target.value)} />
            <button type="submit">Search</button>
          </div>
        </form>
        {resource.status === 'loading' && <p role="status">Loading expressions…</p>}
        {resource.status === 'phase' && <p className="area-state" role="status">
          {inbox ? 'Inbox' : 'Library search'} is unavailable in the current backend phase.
        </p>}
        {resource.status === 'error' && <div className="area-state">
          <p role="alert">Could not load expressions.</p>
          <button className="secondary" type="button" onClick={retry}>Retry</button>
        </div>}
        {resource.status === 'invalid' && <p role="alert">Check the search text and try again.</p>}
        {resource.status === 'missing' && <p className="area-state" role="status">The search endpoint is unavailable.</p>}
        {resource.status === 'ready' && <>
          {resource.data.items.length === 0 ? (
            <p className="area-state" role="status">
              {request.query ? 'No expressions match this search.' : inbox ? 'No expressions are waiting for a meaning.' : 'Your Library is empty.'}
            </p>
          ) : (
            <ul className="result-list">
              {resource.data.items.map(({ item, matches }) => {
                const excerpt = matches.find(match => match.excerpt && match.excerpt !== item.canonicalText)?.excerpt;
                return <li key={item.id}>
                  <button className="result-row" type="button" onClick={event => {
                    restoreFocus.current = event.currentTarget;
                    setSelected(item);
                  }}>
                    <strong className="linguistic-text">{item.canonicalText}</strong>
                    {excerpt && <small className="linguistic-text">{excerpt}</small>}
                  </button>
                </li>;
              })}
            </ul>
          )}
          {(cursorHistory.length > 0 || resource.data.nextCursor) && <nav className="pagination" aria-label="Search result pages">
            <button className="secondary" type="button" disabled={!cursorHistory.length} onClick={() => {
              setRequest({ query: request.query, cursor: cursorHistory.at(-1) });
              setCursorHistory(history => history.slice(0, -1));
            }}>Previous</button>
            <button className="secondary" type="button" disabled={!resource.data.nextCursor} onClick={() => {
              setCursorHistory(history => [...history, request.cursor]);
              setRequest({ query: request.query, cursor: resource.data.nextCursor });
            }}>Next</button>
          </nav>}
        </>}
      </div>
      {selected && <Expression
        item={selected}
        onBack={() => setSelected(null)}
        onUnauthorized={onUnauthorized}
      />}
    </>
  );
}

function Expression({ item, onBack, onUnauthorized }: ViewProps & {
  item: SearchResult['items'][number]['item'];
  onBack: () => void;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { heading.current?.focus(); }, []);
  const load = useCallback((signal: AbortSignal) => getItem(item.id, signal), [item.id]);
  const { resource, retry } = useResource(load, onUnauthorized);
  return (
    <article className="expression">
      <button className="secondary" type="button" onClick={onBack}>Back to results</button>
      <h2 ref={heading} tabIndex={-1} className="linguistic-text">
        {resource.status === 'ready' ? resource.data.item.canonicalText : item.canonicalText}
      </h2>
      {resource.status === 'loading' && <p role="status">Loading expression…</p>}
      {resource.status === 'phase' && <p role="status">Expression details are unavailable in the current backend phase.</p>}
      {resource.status === 'missing' && <p role="status">This expression is no longer available.</p>}
      {(resource.status === 'error' || resource.status === 'invalid') && <div>
        <p role="alert">Could not load this expression.</p>
        <button className="secondary" type="button" onClick={retry}>Retry</button>
      </div>}
      {resource.status === 'ready' && <>
        <h3>Meanings</h3>
        {resource.data.meanings.items.length === 0
          ? <p>No meanings yet.</p>
          : <ul className="expression-list">{resource.data.meanings.items.map(meaning =>
            <li className="linguistic-text" key={meaning.id}>{meaning.definition}</li>)}</ul>}
        <h3>Forms</h3>
        <ul className="expression-list">{resource.data.forms.items.map(form =>
          <li className="linguistic-text" key={form.id}>{form.text}{form.canonical && <small>Canonical</small>}</li>)}</ul>
      </>}
    </article>
  );
}

const receiptStates: Record<Receipt['state'], string> = {
  committed: 'Committed',
  completed: 'Completed',
  in_progress: 'In progress',
  unknown_or_expired: 'Unknown or expired',
};

function ReceiptLookup({ onUnauthorized }: ViewProps) {
  const [key, setKey] = useState('');
  const [submitted, setSubmitted] = useState<{ key: string } | null>(null);
  const load = useCallback((signal: AbortSignal) => getReceipt(submitted?.key ?? '', signal), [submitted]);
  const { resource, retry } = useResource(submitted ? load : null, onUnauthorized);
  return (
    <>
      <p className="description">Check the outcome of a request using its receipt key.</p>
      <form className="search-form" onSubmit={event => {
        event.preventDefault();
        setSubmitted({ key: key.trim() });
      }}>
        <label htmlFor="receipt-key">Receipt key</label>
        <div className="input-actions">
          <input id="receipt-key" value={key} onChange={event => setKey(event.target.value)}
            spellCheck={false} autoComplete="off" required maxLength={49} pattern="[0-9]{8}T[0-9]{6}Z_[0-9a-f]{32}"
            aria-describedby="receipt-format" />
          <button type="submit">Check</button>
        </div>
        <p className="description field-hint" id="receipt-format">Use the key shown for the original request.</p>
      </form>
      {submitted && resource.status === 'loading' && <p role="status">Checking receipt…</p>}
      {resource.status === 'ready' && <div className="area-state" role="status">
        <h2>{receiptStates[resource.data.state]}</h2>
        {resource.data.state === 'unknown_or_expired' && <p>This status cannot confirm whether the original request was saved. Check its outcome before retrying.</p>}
        {resource.data.operationId && <p className="operation-id">Operation ID {resource.data.operationId}</p>}
      </div>}
      {resource.status === 'phase' && <p role="status">Receipt lookup is unavailable in the current backend phase.</p>}
      {resource.status === 'invalid' && <p role="alert">Enter a valid receipt key.</p>}
      {resource.status === 'missing' && <p role="alert">The receipt endpoint is unavailable.</p>}
      {resource.status === 'error' && <div className="area-state">
        <p role="alert">Could not check the receipt.</p>
        <button type="button" className="secondary" onClick={retry}>Retry</button>
      </div>}
    </>
  );
}
