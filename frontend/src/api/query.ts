import { useEffect } from 'react';
import { pagesPreview } from '../app/runtime';
import { useWorkspaceSession } from '../features/auth/workspace-session';
import type { ApiError } from './client';

type Resource<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T }
  | { status: 'phase' | 'error' | 'missing' | 'invalid' };

export function useApiResource<Query extends {
  currentData?: unknown;
  error?: object;
  isUninitialized: boolean;
  isFetching: boolean;
  isError: boolean;
  refetch: () => unknown;
}>(query: Query): { resource: Resource<Exclude<Query['currentData'], undefined>>; retry: () => void } {
  const { onUnauthorized } = useWorkspaceSession();
  const error = query.error && 'status' in query.error ? query.error as ApiError : undefined;

  useEffect(() => {
    if (error?.status === 401) onUnauthorized();
  }, [error, onUnauthorized]);

  type Data = Exclude<Query['currentData'], undefined>;
  let resource: Resource<Data>;
  if (pagesPreview) {
    resource = { status: 'phase' };
  } else if (error?.status === 401 || query.isUninitialized || (query.isFetching && (query.isError || query.currentData === undefined))) {
    resource = { status: 'loading' };
  } else if (!query.isError && query.currentData !== undefined) {
    resource = { status: 'ready', data: query.currentData as Data };
  } else if (error?.code === 'PHASE_UNAVAILABLE') {
    resource = { status: 'phase' };
  } else if (error?.status === 404) {
    resource = { status: 'missing' };
  } else if (error?.status === 400) {
    resource = { status: 'invalid' };
  } else {
    resource = { status: 'error' };
  }

  return { resource, retry: () => { if (!query.isUninitialized) void query.refetch(); } };
}
