import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router';
import { useWorkspaceSession } from '../auth/workspace-session';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { sampleCatalog, sampleSearch } from '../../preview/sample-data';
import { getCatalog } from '../capture/api';
import { searchKnowledge, type SearchRequest } from './api';
import { useSearchViews, type SearchKind } from './SearchLayout';

export function KnowledgeSearch({ kind }: { kind: SearchKind }) {
  const { views, update } = useSearchViews();
  const { csrf, onUnauthorized } = useWorkspaceSession();
  const { draft, modeDraft, languageDraft, request, cursorHistory, focusItem } = views[kind];
  const inbox = kind === 'inbox';
  const title = inbox ? 'Inbox' : 'Library';
  const returnTo = inbox ? '/inbox' : '/library';
  const [returningItem] = useState(focusItem);
  const resultLink = useRef<HTMLAnchorElement>(null);
  const query: SearchRequest = {
    query: request.query,
    mode: request.mode,
    cursor: request.cursor,
    languageIds: request.languageId ? [request.languageId] : undefined,
    scope: 'active',
    limit: 25,
    enrichmentFilter: inbox ? 'without_meaning' : 'any',
  };
  const { resource: server, retry } = useApiQuery({
    key: ['search', query],
    load: signal => searchKnowledge(query, csrf, signal),
    onUnauthorized,
  });
  const { resource: catalog } = useApiQuery({ key: ['catalog'], load: getCatalog, onUnauthorized });
  const languages = pagesPreview ? sampleCatalog.languages : catalog.status === 'ready' ? catalog.data.languages : [];
  const resource = pagesPreview ? { status: 'ready' as const, data: sampleSearch(query) } : server;

  useEffect(() => {
    if (!returningItem || focusItem !== returningItem || resource.status !== 'ready' || !resultLink.current) return;
    resultLink.current.focus();
    update(kind, view => ({ ...view, focusItem: undefined }));
  }, [focusItem, returningItem, kind, resource.status, update]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = draft.trim();
    const languageId = languageDraft || undefined;
    if (request.query === value && request.mode === modeDraft && request.languageId === languageId && !request.cursor) {
      retry();
      return;
    }
    update(kind, view => ({ ...view, cursorHistory: [], request: { query: value, mode: modeDraft, languageId } }));
  }

  return (
    <>
      <h1 tabIndex={-1}>{title}</h1>
      {inbox && <p className="description">Expressions without a meaning yet.</p>}
      <form className="search-form" onSubmit={submit}>
        <label htmlFor="knowledge-query">Search {title}</label>
        <div className="input-actions">
          <input id="knowledge-query" type="search" value={draft} maxLength={4096}
            onChange={event => {
              const value = event.target.value;
              update(kind, view => ({ ...view, draft: value }));
            }} />
          <button type="submit">Search</button>
        </div>
        <details className="search-filters">
          <summary>Search filters</summary>
          <div>
            <label>Search in
              <select value={modeDraft} onChange={event => {
                const mode = event.target.value as SearchRequest['mode'];
                update(kind, view => ({ ...view, modeDraft: mode }));
              }}>
                <option value="all">All fields</option>
                <option value="form">Forms</option>
                <option value="meaning_usage">Meanings and usages</option>
              </select>
            </label>
            <label>Language
              <select value={languageDraft} onChange={event => {
                const language = event.target.value;
                update(kind, view => ({ ...view, languageDraft: language }));
              }}>
                <option value="">All languages</option>
                {languages.map(language => <option key={language.id} value={language.id}>{language.label}</option>)}
              </select>
            </label>
          </div>
        </details>
      </form>
      {resource.status === 'loading' && <p role="status">Loading expressions…</p>}
      {resource.status === 'phase' && <p className="area-state" role="status">
        {inbox ? 'Inbox' : 'Library search'} is unavailable {pagesPreview ? 'in this preview' : 'in the current backend phase'}.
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
                <Link className="result-row" to={`/items/${encodeURIComponent(item.id)}`} state={{ returnTo }}
                  ref={returningItem === item.id ? resultLink : undefined}
                  onClick={() => update(kind, view => ({ ...view, focusItem: item.id }))}>
                  <strong className="linguistic-text">{item.canonicalText}</strong>
                  {excerpt && <small className="linguistic-text">{excerpt}</small>}
                </Link>
              </li>;
            })}
          </ul>
        )}
        {(cursorHistory.length > 0 || resource.data.nextCursor) && <nav className="pagination" aria-label="Search result pages">
          <button className="secondary" type="button" disabled={!cursorHistory.length} onClick={() => {
            update(kind, view => ({
              ...view,
              request: { ...request, cursor: cursorHistory.at(-1) },
              cursorHistory: cursorHistory.slice(0, -1),
            }));
          }}>Previous</button>
          <button className="secondary" type="button" disabled={!resource.data.nextCursor} onClick={() => {
            const cursor = resource.data.nextCursor;
            if (!cursor) return;
            update(kind, view => ({
              ...view,
              request: { ...request, cursor },
              cursorHistory: [...cursorHistory, request.cursor],
            }));
          }}>Next</button>
        </nav>}
      </>}
    </>
  );
}
