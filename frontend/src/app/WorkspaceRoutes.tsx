import { useLayoutEffect, type ComponentProps } from 'react';
import { setupListeners } from '@reduxjs/toolkit/query';
import { Provider } from 'react-redux';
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
import { WorkspaceTheme } from '../features/preferences/preferences';
import { clearWorkspace, type AppStore } from './store';

const ignoreUnauthorized = () => {};

export function WorkspaceRoutes({ store, onUnauthorized = ignoreUnauthorized, ...layout }: ComponentProps<typeof WorkspaceLayout> & {
  store: AppStore;
  onUnauthorized?: () => void;
}) {
  const location = useLocation();
  useLayoutEffect(() => {
    const stopListening = setupListeners(store.dispatch);
    return () => {
      stopListening();
      clearWorkspace(store);
    };
  }, [store]);

  return (
    <Provider store={store}>
      <WorkspaceTheme />
      <WorkspaceSessionContext.Provider value={onUnauthorized}>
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
    </Provider>
  );
}
