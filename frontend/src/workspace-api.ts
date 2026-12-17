import type { operations, paths } from './api.gen';
import { readJson } from './api-client';

type Json200<Operation extends { responses: { 200: { content: { 'application/json': unknown } } } }> =
  Operation['responses'][200]['content']['application/json'];

export type Catalog = Json200<operations['getCatalog']>;
export type SearchResult = Json200<operations['searchKnowledge']>;
export type ItemDetail = Json200<operations['getItem']>;
export type Receipt = Json200<operations['getReceipt']>;
type SearchRequest = operations['searchKnowledge']['requestBody']['content']['application/json'];

const catalogPath = '/catalog' satisfies keyof paths;
const searchPath = '/search' satisfies keyof paths;
const itemPath = '/items/{id}' satisfies keyof paths;
const receiptPath = '/receipts/{key}' satisfies keyof paths;

export function getCatalog(signal: AbortSignal) {
  return readJson<Catalog>(catalogPath, { signal });
}

export function searchKnowledge(query: SearchRequest, csrf: string, signal: AbortSignal) {
  const headers: operations['searchKnowledge']['parameters']['header'] & { 'Content-Type': string } = {
    'X-CSRF-Token': csrf,
    'Content-Type': 'application/json',
  };
  return readJson<SearchResult>(searchPath, { method: 'POST', headers, body: JSON.stringify(query), signal });
}

export function getItem(id: operations['getItem']['parameters']['path']['id'], signal: AbortSignal) {
  return readJson<ItemDetail>(itemPath.replace('{id}', encodeURIComponent(id)) as `/items/${string}`, { signal });
}

export function getReceipt(key: operations['getReceipt']['parameters']['path']['key'], signal: AbortSignal) {
  return readJson<Receipt>(receiptPath.replace('{key}', encodeURIComponent(key)) as `/receipts/${string}`, { signal });
}
