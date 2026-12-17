import { readJson } from '../../api/client';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

export type Receipt = Json200<operations['getReceipt']>;
type ReceiptKey = operations['getReceipt']['parameters']['path']['key'];

export function getReceipt(key: ReceiptKey, signal: AbortSignal) {
  return readJson<Receipt>(`/receipts/${encodeURIComponent(key)}`, { signal });
}
