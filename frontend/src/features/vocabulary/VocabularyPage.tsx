import { useState } from 'react';
import { pagesPreview } from '../../app/runtime';
import { useApiQuery } from '../../api/query';
import { sampleCatalog } from '../../preview/sample-data';
import { useWorkspaceSession } from '../auth/workspace-session';
import { getCatalog } from '../capture/api';

export function VocabularyPage() {
  const { onUnauthorized } = useWorkspaceSession();
  const [dimensionId, setDimensionId] = useState('');
  const [cursors, setCursors] = useState<(string | undefined)[]>([undefined]);
  const cursor = cursors.at(-1);
  const { resource: catalog, retry: retryCatalog } = useApiQuery({
    key: ['catalog'], load: getCatalog, onUnauthorized,
  });
  const filtered = Boolean(dimensionId || cursor);
  const { resource: valuesPage, retry: retryValues } = useApiQuery({
    key: ['catalog', 'vocabulary', dimensionId, cursor],
    load: signal => getCatalog(signal, { dimensionId: dimensionId || undefined, cursor }),
    enabled: filtered,
    onUnauthorized,
  });
  const metadata = pagesPreview ? sampleCatalog : catalog.status === 'ready' ? catalog.data : undefined;
  const resource = pagesPreview ? { status: 'ready' as const, data: sampleCatalog } : filtered ? valuesPage : catalog;
  const retry = filtered ? retryValues : retryCatalog;
  const values = resource.status === 'ready'
    ? resource.data.values.filter(value => !dimensionId || value.dimensionId === dimensionId)
    : [];
  const nextCursor = resource.status === 'ready' ? resource.data.nextCursor : undefined;

  return (
    <section aria-labelledby="vocabulary-heading">
      <h1 id="vocabulary-heading" tabIndex={-1}>Vocabulary</h1>
      <p className="description">Browse the values used to classify meanings and usages.</p>
      {metadata && <label className="catalog-filter">
        Dimension
        <select value={dimensionId} onChange={event => {
          setDimensionId(event.target.value);
          setCursors([undefined]);
        }}>
          <option value="">All dimensions</option>
          {metadata.dimensions.map(dimension => <option value={dimension.id} key={dimension.id}>{dimension.label}</option>)}
        </select>
      </label>}
      {resource.status === 'loading' && <p role="status">Loading vocabulary…</p>}
      {resource.status === 'phase' && <p className="area-state" role="status">The vocabulary catalog is unavailable in the current backend phase.</p>}
      {(resource.status === 'error' || resource.status === 'invalid' || resource.status === 'missing') &&
        <div className="area-state">
          <p role="alert">Could not load the vocabulary catalog.</p>
          <button className="secondary" type="button" onClick={retry}>Retry</button>
        </div>}
      {resource.status === 'ready' && <>
        {values.length ? <ul className="catalog-list">
          {values.map(value => <li key={value.id}>
            <strong>{value.label}</strong>
            <small>{metadata?.dimensions.find(dimension => dimension.id === value.dimensionId)?.label} · {value.origin}</small>
            {value.definition && <p>{value.definition}</p>}
          </li>)}
        </ul> : <p role="status">No vocabulary values for this selection.</p>}
        {(cursors.length > 1 || nextCursor) && <nav className="pagination" aria-label="Vocabulary pages">
          <button className="secondary" type="button" disabled={cursors.length < 2}
            onClick={() => setCursors(previous => previous.slice(0, -1))}>Previous</button>
          <button className="secondary" type="button" disabled={!nextCursor}
            onClick={() => setCursors(previous => [...previous, nextCursor])}>Next</button>
        </nav>}
      </>}
    </section>
  );
}
