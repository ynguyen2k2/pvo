import { createContext, useContext } from 'react';

export const WorkspaceSessionContext = createContext<(() => void) | null>(null);

export function useWorkspaceSession() {
  const onUnauthorized = useContext(WorkspaceSessionContext);
  if (!onUnauthorized) throw new Error('Workspace session is unavailable.');
  return { onUnauthorized };
}
