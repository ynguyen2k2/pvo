import { useCallback, useState } from 'react';
import { Outlet, useOutletContext } from 'react-router';
import type { SearchRequest } from './api';

export type SearchKind = 'library' | 'inbox';

export type SearchView = {
  draft: string;
  modeDraft: SearchRequest['mode'];
  languageDraft: string;
  request: { query: string; mode: SearchRequest['mode']; languageId?: string; cursor?: string };
  cursorHistory: (string | undefined)[];
  focusItem?: string;
};

type SearchContext = {
  views: Record<SearchKind, SearchView>;
  update: (kind: SearchKind, change: (view: SearchView) => SearchView) => void;
};

function emptyView(): SearchView {
  return { draft: '', modeDraft: 'all', languageDraft: '', request: { query: '', mode: 'all' }, cursorHistory: [] };
}

export function SearchLayout() {
  const [views, setViews] = useState(() => ({ library: emptyView(), inbox: emptyView() }));

  const update = useCallback((kind: SearchKind, change: (view: SearchView) => SearchView) => {
    setViews(previous => ({ ...previous, [kind]: change(previous[kind]) }));
  }, []);
  return <Outlet context={{ views, update } satisfies SearchContext} />;
}

export function useSearchViews() {
  return useOutletContext<SearchContext>();
}
