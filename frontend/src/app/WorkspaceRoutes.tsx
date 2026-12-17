import { useEffect, useMemo, useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Navigate, Route, Routes, useLocation } from 'react-router';
import { ExpressionPage } from '../features/knowledge/ExpressionPage';
import { ReceiptLookup } from '../features/operations/ReceiptLookup';
import { SearchLayout } from '../features/search/SearchLayout';
import { KnowledgeSearch } from '../features/search/KnowledgeSearch';
import { VocabularyPage } from '../features/vocabulary/VocabularyPage';
import { CollectionStudio } from '../features/capture/CollectionStudio';
import { PasswordPage, ProfilePage } from '../features/profile/ProfilePage';
import { SettingsPage } from '../features/preferences/SettingsPage';
import { WorkspaceLayout } from './WorkspaceLayout';
import { WorkspaceSessionContext } from '../features/auth/workspace-session';
import { workspacePath } from './routes';
import type { ComponentProps } from 'react';
import type { Session } from '../features/auth/api';

const ignoreUnauthorized = () => {};

export function WorkspaceRoutes({ session, onUnauthorized = ignoreUnauthorized, ...layout }: ComponentProps<typeof WorkspaceLayout> & {
  session?: Session;
  onUnauthorized?: () => void;
}) {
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

  const csrf = session?.csrfToken ?? '';
  const context = useMemo(() => ({ csrf, onUnauthorized }), [csrf, onUnauthorized]);

  return (
    <QueryClientProvider client={client}>
      <WorkspaceSessionContext.Provider value={context}>
        <Routes>
          <Route element={<WorkspaceLayout {...layout} />}>
            <Route element={<SearchLayout />}>
              <Route path="/library" element={<KnowledgeSearch key="library" kind="library" />} />
              <Route path="/inbox" element={<KnowledgeSearch key="inbox" kind="inbox" />} />
              <Route path="/items/:id" element={<ExpressionPage />} />
            </Route>
            <Route path="/vocabulary" element={<VocabularyPage />} />
            <Route path="/operations" element={<ReceiptLookup />} />
            <Route path="/collection" element={<CollectionStudio />} />
            <Route path="/profile" element={<ProfilePage />} />
            <Route path="/profile/password" element={<PasswordPage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="/languages" element={<SettingsPage key="languages" languagesOnly />} />
          </Route>
          <Route path="/login" element={<Navigate to={workspacePath(location.state?.returnTo)} replace />} />
          <Route path="*" element={<Navigate to="/library" replace />} />
        </Routes>
      </WorkspaceSessionContext.Provider>
    </QueryClientProvider>
  );
}
