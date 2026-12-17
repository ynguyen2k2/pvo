import { useCallback, useState } from 'react';
import { Outlet, useOutletContext } from 'react-router';

export type SearchKind = 'library' | 'inbox';

export type SearchView = {
  draft: string;
  request: { query: string; cursor?: string };
  cursorHistory: (string | undefined)[];
  focusItem?: string;
};

type SearchContext = {
  views: Record<SearchKind, SearchView>;
  update: (kind: SearchKind, change: (view: SearchView) => SearchView) => void;
};

function emptyView(): SearchView {
  return { draft: '', request: { query: '' }, cursorHistory: [] };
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
