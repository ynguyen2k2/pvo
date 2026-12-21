import { baseApi } from '../../api/base-api';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

export type SearchResult = Json200<operations['searchKnowledge']>;
export type SearchRequest = operations['searchKnowledge']['requestBody']['content']['application/json'];

export const { useSearchKnowledgeQuery } = baseApi.injectEndpoints({
  endpoints: build => ({
    // The POST is a read-only search. The CSRF header still applies.
    searchKnowledge: build.query<SearchResult, SearchRequest>({
      query: data => ({ url: '/search', method: 'POST', data, useCsrf: true }),
    }),
  }),
});
