import { baseApi } from '../../api/base-api';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

type Catalog = Json200<operations['getCatalog']>;
type CatalogFilters = NonNullable<operations['getCatalog']['parameters']['query']>;

export const { useGetCatalogQuery } = baseApi.injectEndpoints({
  endpoints: build => ({
    getCatalog: build.query<Catalog, CatalogFilters | void>({
      query: params => ({ url: '/catalog', params }),
    }),
  }),
});
