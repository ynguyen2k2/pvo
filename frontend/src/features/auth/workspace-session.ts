import { createContext, useContext } from 'react';

export type WorkspaceSession = { csrf: string; onUnauthorized: () => void };

export const WorkspaceSessionContext = createContext<WorkspaceSession | null>(null);

export function useWorkspaceSession() {
  const session = useContext(WorkspaceSessionContext);
  if (!session) throw new Error('Workspace session is unavailable.');
  return session;
}
