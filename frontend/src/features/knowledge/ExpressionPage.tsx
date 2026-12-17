import { useState } from 'react';
import { Link, useLocation, useParams } from 'react-router';
import { useWorkspaceSession } from '../auth/workspace-session';
import { itemIdPattern } from '../../app/routes';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { sampleCatalog, sampleItem } from '../../preview/sample-data';
import { getCatalog } from '../capture/api';
import { getItem } from './api';
import type { components } from '../../api/generated';

type Detail = components['schemas']['ItemDetail'];
type Catalog = components['schemas']['Catalog'];

export function ExpressionPage() {
  const { id = '' } = useParams();
  const location = useLocation();
  const { onUnauthorized } = useWorkspaceSession();
  const valid = itemIdPattern.test(id);
  const { resource: server, retry } = useApiQuery({
    key: ['item', id],
    load: signal => getItem(id, signal),
    enabled: valid,
    onUnauthorized,
  });
  const demo = pagesPreview && valid ? sampleItem(id) : undefined;
  const resource = pagesPreview
    ? demo ? { status: 'ready' as const, data: demo } : { status: 'missing' as const }
    : server;
  const { resource: catalog } = useApiQuery({
    key: ['catalog'], load: getCatalog, enabled: resource.status === 'ready', onUnauthorized,
  });
  const metadata = pagesPreview ? sampleCatalog : catalog.status === 'ready' ? catalog.data : undefined;
  const returnTo = location.state?.returnTo === '/inbox' ? '/inbox' : '/library';

  return (
    <article className="expression">
      <Link className="secondary button-link" to={returnTo}>Back to results</Link>
      <h1 tabIndex={-1} className="linguistic-text">
        {resource.status === 'ready' ? resource.data.item.canonicalText : 'Expression'}
      </h1>
      {!valid && <p role="alert">This expression link is invalid.</p>}
      {valid && resource.status === 'loading' && <p role="status">Loading expression…</p>}
      {resource.status === 'phase' && <p role="status">Expression details are unavailable in the current backend phase.</p>}
      {valid && resource.status === 'missing' && <p role="status">This expression is no longer available.</p>}
      {(resource.status === 'error' || resource.status === 'invalid') && <div>
        <p role="alert">Could not load this expression.</p>
        <button className="secondary" type="button" onClick={retry}>Retry</button>
      </div>}
      {resource.status === 'ready' && <ExpressionSections key={id} detail={resource.data} catalog={metadata} returnTo={returnTo} />}
    </article>
  );
}

const sections = ['Meanings', 'Forms', 'Connections'] as const;

function ExpressionSections({ detail, catalog, returnTo }: { detail: Detail; catalog?: Catalog; returnTo: string }) {
  const [section, setSection] = useState<(typeof sections)[number]>('Meanings');
  const language = catalog?.languages.find(candidate => candidate.id === detail.item.languageId)?.label;
  const types = catalog?.knowledgeTypes.filter(type => detail.item.typeIds.includes(type.id)).map(type => type.label) ?? [];
  const metadata = [language, ...types].filter(Boolean).join(' · ');

  return (
    <>
      {metadata && <p className="description">{metadata}</p>}
      {detail.notes && <p className="linguistic-text">{detail.notes}</p>}
      <div className="detail-sections" role="group" aria-label="Expression details">
        {sections.map(option => <button className="secondary" key={option} type="button"
          aria-pressed={section === option} onClick={() => setSection(option)}>{option}</button>)}
      </div>
      <h2>{section}</h2>
      {section === 'Meanings' && (detail.meanings.items.length ? (
        <ul className="expression-list">
          {detail.meanings.items.map(meaning => <li key={meaning.id}>
            <p className="linguistic-text">{meaning.definition}</p>
            {meaning.pos && <small>{meaning.pos}</small>}
            {meaning.notes && <p className="description linguistic-text">{meaning.notes}</p>}
          </li>)}
        </ul>
      ) : <p>No meanings yet.</p>)}
      {section === 'Forms' && (detail.forms.items.length ? (
        <ul className="expression-list">
          {detail.forms.items.map(form => <li className="linguistic-text" key={form.id}>
            {form.text}<small>{form.canonical ? 'Canonical' : 'Alternative'}</small>
          </li>)}
        </ul>
      ) : <p>No forms available.</p>)}
      {section === 'Connections' && (detail.relationships.items.length ? (
        <ul className="expression-list">
          {detail.relationships.items.map(relationship => {
            const endpoint = relationship.otherEndpoint ?? (relationship.source.id === detail.item.id ? relationship.target : relationship.source);
            const label = relationship.displayLabel
              ?? catalog?.relationshipTypes.find(type => type.id === relationship.typeId)?.label
              ?? 'Connection';
            const sampleLabel = pagesPreview ? sampleItem(endpoint.id)?.item.canonicalText : undefined;
            return <li key={relationship.id}>
              <strong>{label}</strong>
              {relationship.explanation && <p className="linguistic-text">{relationship.explanation}</p>}
              {endpoint.kind === 'item' && <Link to={`/items/${encodeURIComponent(endpoint.id)}`} state={{ returnTo }}>
                {sampleLabel ?? 'Open connected expression'}
              </Link>}
            </li>;
          })}
        </ul>
      ) : <p>No connections yet.</p>)}
    </>
  );
}
