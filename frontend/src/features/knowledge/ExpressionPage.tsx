import { Link, useLocation, useParams } from 'react-router';
import { useWorkspaceSession } from '../auth/workspace-session';
import { itemIdPattern } from '../../app/routes';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { getItem } from './api';

export function ExpressionPage() {
  const { id = '' } = useParams();
  const location = useLocation();
  const { onUnauthorized } = useWorkspaceSession();
  const valid = itemIdPattern.test(id);
  const { resource, retry } = useApiQuery({
    key: ['item', id],
    load: signal => getItem(id, signal),
    enabled: valid,
    onUnauthorized,
  });
  const returnTo = location.state?.returnTo === '/inbox' ? '/inbox' : '/library';

  return (
    <article className="expression">
      <Link className="secondary button-link" to={returnTo}>Back to results</Link>
      <h1 tabIndex={-1} className="linguistic-text">
        {resource.status === 'ready' ? resource.data.item.canonicalText : 'Expression'}
      </h1>
      {!valid && <p role="alert">This expression link is invalid.</p>}
      {valid && resource.status === 'loading' && <p role="status">Loading expression…</p>}
      {resource.status === 'phase' && <p role="status">Expression details are unavailable {pagesPreview ? 'in this preview' : 'in the current backend phase'}.</p>}
      {resource.status === 'missing' && <p role="status">This expression is no longer available.</p>}
      {(resource.status === 'error' || resource.status === 'invalid') && <div>
        <p role="alert">Could not load this expression.</p>
        <button className="secondary" type="button" onClick={retry}>Retry</button>
      </div>}
      {resource.status === 'ready' && <>
        <h2>Meanings</h2>
        {resource.data.meanings.items.length === 0
          ? <p>No meanings yet.</p>
          : <ul className="expression-list">{resource.data.meanings.items.map(meaning =>
            <li className="linguistic-text" key={meaning.id}>{meaning.definition}</li>)}</ul>}
        <h2>Forms</h2>
        <ul className="expression-list">{resource.data.forms.items.map(form =>
          <li className="linguistic-text" key={form.id}>{form.text}{form.canonical && <small>Canonical</small>}</li>)}</ul>
      </>}
    </article>
  );
}
