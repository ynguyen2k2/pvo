import { readJson } from '../../api/client';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

export type SearchResult = Json200<operations['searchKnowledge']>;
export type SearchRequest = operations['searchKnowledge']['requestBody']['content']['application/json'];

export function searchKnowledge(query: SearchRequest, csrf: string, signal: AbortSignal) {
  const headers: operations['searchKnowledge']['parameters']['header'] & { 'Content-Type': string } = {
    'X-CSRF-Token': csrf,
    'Content-Type': 'application/json',
  };
  return readJson<SearchResult>('/search', { method: 'POST', headers, body: JSON.stringify(query), signal });
}
