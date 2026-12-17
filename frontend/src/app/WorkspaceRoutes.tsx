import { useEffect, useMemo, useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { ExpressionPage } from '../features/knowledge/ExpressionPage';
import { ReceiptLookup } from '../features/operations/ReceiptLookup';
import { SearchLayout } from '../features/search/SearchLayout';
import { KnowledgeSearch } from '../features/search/KnowledgeSearch';
import { WorkspaceLayout } from './WorkspaceLayout';
import { WorkspaceSessionContext } from '../features/auth/workspace-session';
import { workspacePath } from './routes';
import type { ComponentProps } from 'react';
import type { Session } from '../features/auth/api';

export function WorkspaceRoutes(props: ComponentProps<typeof WorkspaceLayout> & { session: Session }) {
  const [client] = useState(() => new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 60_000 },
      mutations: { retry: false },
    },
  }));
  const location = useLocation();

  useEffect(() => () => {
    void client.cancelQueries();
    client.clear();
  }, [client]);

  const session = useMemo(() => ({ csrf: props.session.csrfToken, onUnauthorized: props.onUnauthorized }),
    [props.session.csrfToken, props.onUnauthorized]);

  return (
    <QueryClientProvider client={client}>
      <WorkspaceSessionContext.Provider value={session}>
        <Routes>
          <Route element={<WorkspaceLayout {...props} />}>
            <Route element={<SearchLayout />}>
              <Route path="/library" element={<KnowledgeSearch key="library" kind="library" />} />
              <Route path="/inbox" element={<KnowledgeSearch key="inbox" kind="inbox" />} />
              <Route path="/items/:id" element={<ExpressionPage />} />
            </Route>
            <Route path="/operations" element={<ReceiptLookup />} />
          </Route>
          <Route path="/login" element={<Navigate to={workspacePath(location.state?.returnTo)} replace />} />
          <Route path="*" element={<Navigate to="/library" replace />} />
        </Routes>
      </WorkspaceSessionContext.Provider>
    </QueryClientProvider>
  );
}
