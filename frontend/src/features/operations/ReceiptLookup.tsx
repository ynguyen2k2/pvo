import { useState } from 'react';
import { useWorkspaceSession } from '../auth/workspace-session';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { getReceipt, type Receipt } from './api';

const receiptStates: Record<Receipt['state'], string> = {
  committed: 'Committed',
  completed: 'Completed',
  in_progress: 'In progress',
  unknown_or_expired: 'Unknown or expired',
};

export function ReceiptLookup() {
  const { onUnauthorized } = useWorkspaceSession();
  const [key, setKey] = useState('');
  const [submitted, setSubmitted] = useState<{ key: string } | null>(null);
  const { resource, retry } = useApiQuery({
    key: ['receipt', submitted?.key],
    load: signal => getReceipt(submitted?.key ?? '', signal),
    enabled: submitted !== null,
    gcTime: 0,
    onUnauthorized,
  });
  return (
    <>
      <h1 tabIndex={-1}>Receipt lookup</h1>
      <p className="description">Check the outcome of a request using its receipt key.</p>
      <form className="search-form" onSubmit={event => {
        event.preventDefault();
        const value = key.trim();
        if (value === submitted?.key) retry();
        else setSubmitted({ key: value });
      }}>
        <label htmlFor="receipt-key">Receipt key</label>
        <div className="input-actions">
          <input id="receipt-key" value={key} onChange={event => setKey(event.target.value)}
            disabled={pagesPreview} spellCheck={false} autoComplete="off" required maxLength={49} pattern="[0-9]{8}T[0-9]{6}Z_[0-9a-f]{32}"
            aria-describedby="receipt-format" />
          <button type="submit" disabled={pagesPreview}>Check</button>
        </div>
        <p className="description field-hint" id="receipt-format">Use the key shown for the original request.</p>
      </form>
      {submitted && resource.status === 'loading' && <p role="status">Checking receipt…</p>}
      {resource.status === 'ready' && <div className="area-state" role="status">
        <h2>{receiptStates[resource.data.state]}</h2>
        {resource.data.state === 'unknown_or_expired' && <p>This status cannot confirm whether the original request was saved. Check its outcome before retrying.</p>}
        {resource.data.operationId && <p className="operation-id">Operation ID {resource.data.operationId}</p>}
      </div>}
      {resource.status === 'phase' && <p role="status">Receipt lookup is unavailable {pagesPreview ? 'in this preview' : 'in the current backend phase'}.</p>}
      {resource.status === 'invalid' && <p role="alert">Enter a valid receipt key.</p>}
      {resource.status === 'missing' && <p role="alert">The receipt endpoint is unavailable.</p>}
      {resource.status === 'error' && <div className="area-state">
        <p role="alert">Could not check the receipt.</p>
        <button type="button" className="secondary" onClick={retry}>Retry</button>
      </div>}
    </>
  );
}
