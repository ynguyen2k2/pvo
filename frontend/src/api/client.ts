import type { components } from './generated';
import { pagesPreview } from '../app/runtime';

export function request(path: `/${string}`, options: RequestInit = {}) {
  if (pagesPreview) return Promise.reject(new Error('The public preview has no API connection.'));
  return fetch('/api/v1' + path, { ...options, credentials: 'same-origin', cache: 'no-store' });
}

export class ApiError extends Error {
  constructor(readonly status: number, readonly code: components['schemas']['Error']['code'] | undefined) {
    super(`PVO API returned ${status}`);
  }
}

export async function readJson<T>(path: `/${string}`, options: RequestInit): Promise<T> {
  const response = await request(path, options);
  if (response.status === 200) return response.json() as Promise<T>;

  const error: Partial<components['schemas']['Error']> | null = await response.json().catch(() => null);
  throw new ApiError(response.status, error?.code);
}
