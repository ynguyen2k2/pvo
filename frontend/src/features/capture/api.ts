import { readJson } from '../../api/client';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

type Catalog = Json200<operations['getCatalog']>;

export function getCatalog(signal: AbortSignal, filters: operations['getCatalog']['parameters']['query'] = {}) {
  const query = new URLSearchParams();
  if (filters.dimensionId) query.set('dimensionId', filters.dimensionId);
  if (filters.cursor) query.set('cursor', filters.cursor);
  return readJson<Catalog>(query.size ? `/catalog?${query}` : '/catalog', { signal });
}
