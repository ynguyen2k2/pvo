import { useEffect } from 'react';
import { useQuery, type QueryKey } from '@tanstack/react-query';
import { ApiError } from './client';
import { pagesPreview } from '../app/runtime';

type Resource<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T }
  | { status: 'phase' | 'error' | 'missing' | 'invalid' };

export function useApiQuery<T>(options: {
  key: QueryKey;
  load: (signal: AbortSignal) => Promise<T>;
  onUnauthorized: () => void;
  enabled?: boolean;
  gcTime?: number;
}) {
  const query = useQuery({
    queryKey: options.key,
    queryFn: ({ signal }) => options.load(signal),
    enabled: !pagesPreview && options.enabled !== false,
    gcTime: options.gcTime,
  });
  const { onUnauthorized } = options;
  const error = query.error instanceof ApiError ? query.error : null;

  useEffect(() => {
    if (error?.status === 401) onUnauthorized();
  }, [error, onUnauthorized]);

  let resource: Resource<T>;
  if (pagesPreview) {
    resource = { status: 'phase' };
  } else if (error?.status === 401 || query.isPending || (query.isError && query.isFetching)) {
    resource = { status: 'loading' };
  } else if (query.isSuccess) {
    resource = { status: 'ready', data: query.data };
  } else if (error?.code === 'PHASE_UNAVAILABLE') {
    resource = { status: 'phase' };
  } else if (error?.status === 404) {
    resource = { status: 'missing' };
  } else if (error?.status === 400) {
    resource = { status: 'invalid' };
  } else {
    resource = { status: 'error' };
  }

  return { resource, retry: () => { if (!pagesPreview) void query.refetch(); } };
}
