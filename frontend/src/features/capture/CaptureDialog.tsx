import { useEffect, useRef, useState } from 'react';
import { getCatalog } from './api';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { sampleCatalog, sampleDuplicate } from '../../preview/sample-data';
import { useWorkspaceSession } from '../auth/workspace-session';
import { usePreferences } from '../preferences/preferences';

export function CaptureDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { onUnauthorized } = useWorkspaceSession();
  const { preferences, update } = usePreferences();
  const dialog = useRef<HTMLDialogElement>(null);
  const [mode, setMode] = useState<'single' | 'batch'>('single');
  const [single, setSingle] = useState('');
  const [batch, setBatch] = useState('');
  const [reviewed, setReviewed] = useState(false);
  const { resource, retry } = useApiQuery({
    key: ['catalog'], load: getCatalog, enabled: open && !pagesPreview, onUnauthorized,
  });

  useEffect(() => {
    if (open && dialog.current && !dialog.current.open) {
      dialog.current.showModal();
      dialog.current.querySelector('textarea')?.focus();
    }
    if (!open && dialog.current?.open) dialog.current.close();
  }, [open]);

  const languages = pagesPreview ? sampleCatalog.languages : resource.status === 'ready' ? resource.data.languages : [];
  const selected = languages.find(option => option.code === preferences.captureLanguage)
    ?? languages.find(option => option.code === 'en');
  const batchRows = batch.split(/\r?\n/).filter(line => line.trim());
  const draftRows = mode === 'single' ? [single].filter(line => line.trim()) : batchRows;
  const rowCount = batchRows.length;

  return (
    <dialog ref={dialog} className="capture-dialog" onClose={onClose}
      aria-labelledby="capture-title" aria-describedby="capture-status">
      <div className="dialog-header">
        <h2 id="capture-title">Quick capture</h2>
        <button type="button" className="secondary" onClick={() => dialog.current?.close()}>Close</button>
      </div>
      <fieldset className="capture-modes">
        <legend>Capture format</legend>
        <label><input type="radio" name="capture-mode" checked={mode === 'single'} onChange={() => { setMode('single'); setReviewed(false); }} />Single</label>
        <label><input type="radio" name="capture-mode" checked={mode === 'batch'} onChange={() => { setMode('batch'); setReviewed(false); }} />Multiple sentences</label>
      </fieldset>
      <div className="capture-field">
        <label htmlFor="capture-language">Language</label>
        <select id="capture-language" value={selected?.id ?? ''} disabled={languages.length === 0}
          onChange={event => {
            const option = languages.find(language => language.id === event.target.value);
            if (option) update({ captureLanguage: option.code });
            setReviewed(false);
          }}>
          <option value="" disabled>{resource.status === 'loading' ? 'Loading languages…' : 'Select a language'}</option>
          {languages.map(option => <option key={option.id} value={option.id}>{option.label}</option>)}
        </select>
        {!pagesPreview && resource.status === 'phase' && <small role="status">The language catalog is unavailable in the current backend phase.</small>}
        {['error', 'invalid', 'missing'].includes(resource.status) && <div>
          <p role="alert">Could not load languages.</p>
          <button type="button" className="secondary" onClick={retry}>Retry</button>
        </div>}
      </div>
      {mode === 'single' ? <div className="capture-field">
        <label htmlFor="capture-single">Expression</label>
        <textarea id="capture-single" rows={3} value={single} onChange={event => { setSingle(event.target.value); setReviewed(false); }} />
      </div> : <div className="capture-field">
        <label htmlFor="capture-batch">Expressions, one per line</label>
        <textarea id="capture-batch" rows={5} value={batch} aria-describedby="capture-count"
          onChange={event => { setBatch(event.target.value); setReviewed(false); }} />
        <small id="capture-count" role="status">{rowCount} / 50 expressions</small>
        {rowCount > 50 && <p role="alert">Split the draft into batches of at most 50 expressions.</p>}
      </div>}
      <p id="capture-status" className="area-state">
        {pagesPreview
          ? 'You can try the draft controls. Drafts stay in this tab until you reload or close it.'
          : 'Preview and save are unavailable in M0. Your draft stays here until you reload the page or sign out.'}
      </p>
      {pagesPreview ? <>
        <button type="button" disabled={!selected || !draftRows.length || draftRows.length > 50}
          onClick={() => setReviewed(true)}>Review draft</button>
        {reviewed && selected && <section className="area-state capture-review" aria-label="Draft review">
          <h3>Draft review</h3>
          <p>{draftRows.length} {draftRows.length === 1 ? 'expression' : 'expressions'} · {selected.label}. Nothing has been saved.</p>
          <ol>
            {draftRows.map((row, index) => {
              const duplicate = sampleDuplicate(row, selected.id);
              return <li key={index}>
                <span className="linguistic-text">{row}</span>
                {duplicate && <small>Matches a sample expression.</small>}
              </li>;
            })}
          </ol>
        </section>}
      </> : <button type="button" disabled>Preview</button>}
    </dialog>
  );
}
