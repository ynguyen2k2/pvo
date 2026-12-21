import { z } from 'zod';
import { baseApi } from '../../api/base-api';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

export type Receipt = Json200<operations['getReceipt']>;
type ReceiptKey = operations['getReceipt']['parameters']['path']['key'];

export const receiptKeySchema = z.string().regex(/^[0-9]{8}T[0-9]{6}Z_[0-9a-f]{32}$/);
const receiptSchema = z.looseObject({
  key: receiptKeySchema,
  state: z.enum(['committed', 'completed', 'in_progress', 'unknown_or_expired']),
  operationId: z.string().optional(),
});

export const { useGetReceiptQuery } = baseApi.injectEndpoints({
  endpoints: build => ({
    getReceipt: build.query<Receipt, ReceiptKey>({
      query: key => ({ url: `/receipts/${encodeURIComponent(key)}`, schema: receiptSchema }),
      keepUnusedDataFor: 0,
    }),
  }),
});
