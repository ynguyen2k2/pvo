import { baseApi } from '../../api/base-api';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

type ItemDetail = Json200<operations['getItem']>;
type ItemId = operations['getItem']['parameters']['path']['id'];

export const { useGetItemQuery } = baseApi.injectEndpoints({
  endpoints: build => ({
    getItem: build.query<ItemDetail, ItemId>({
      query: id => ({ url: `/items/${encodeURIComponent(id)}` }),
    }),
  }),
});
