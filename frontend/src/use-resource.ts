import { useEffect, useState } from 'react';
import { ApiError } from './api-client';

type Resource<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T }
  | { status: 'phase' | 'error' | 'missing' | 'invalid' };

export function useResource<T>(
  load: ((signal: AbortSignal) => Promise<T>) | null,
  onUnauthorized: () => void,
): { resource: Resource<T>; retry: () => void } {
  const [attempt, setAttempt] = useState(0);
  const [result, setResult] = useState<{
    load: typeof load;
    attempt: number;
    resource: Resource<T>;
  }>();

  useEffect(() => {
    if (!load) return;
    const controller = new AbortController();
    const update = (resource: Resource<T>) => {
      if (!controller.signal.aborted) setResult({ load, attempt, resource });
    };
    load(controller.signal).then(
      data => update({ status: 'ready', data }),
      error => {
        if (controller.signal.aborted) return;
        if (error instanceof ApiError) {
          if (error.status === 401) {
            onUnauthorized();
            return;
          }
          if (error.code === 'PHASE_UNAVAILABLE') {
            update({ status: 'phase' });
            return;
          }
          if (error.status === 400) {
            update({ status: 'invalid' });
            return;
          }
          if (error.status === 404) {
            update({ status: 'missing' });
            return;
          }
        }
        update({ status: 'error' });
      },
    );
    return () => controller.abort();
  }, [load, attempt, onUnauthorized]);

  return {
    resource: result && result.load === load && result.attempt === attempt
      ? result.resource
      : { status: 'loading' },
    retry: () => setAttempt(previous => previous + 1),
  };
}
