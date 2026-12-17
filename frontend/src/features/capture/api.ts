import { readJson } from '../../api/client';
import type { operations } from '../../api/generated';
import type { Json200 } from '../../api/types';

type Catalog = Json200<operations['getCatalog']>;

export function getCatalog(signal: AbortSignal) {
  return readJson<Catalog>('/catalog', { signal });
}
