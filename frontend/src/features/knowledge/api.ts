import { readJson } from '../../api/client';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

type ItemDetail = Json200<operations['getItem']>;
type ItemId = operations['getItem']['parameters']['path']['id'];

export function getItem(id: ItemId, signal: AbortSignal) {
  return readJson<ItemDetail>(`/items/${encodeURIComponent(id)}`, { signal });
}
