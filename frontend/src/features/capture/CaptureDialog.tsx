import { useEffect, useRef, useState } from 'react';
import { getCatalog } from './api';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { useWorkspaceSession } from '../auth/workspace-session';

export function CaptureDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { onUnauthorized } = useWorkspaceSession();
  const dialog = useRef<HTMLDialogElement>(null);
  const [mode, setMode] = useState<'single' | 'batch'>('single');
  const [single, setSingle] = useState('');
  const [batch, setBatch] = useState('');
  const [language, setLanguage] = useState('');
  const { resource, retry } = useApiQuery({
    key: ['catalog'], load: getCatalog, enabled: open, onUnauthorized,
  });

  useEffect(() => {
    if (open && dialog.current && !dialog.current.open) dialog.current.showModal();
    if (!open && dialog.current?.open) dialog.current.close();
  }, [open]);

  const languages = resource.status === 'ready' ? resource.data.languages : [];
  const selected = languages.find(option => option.id === language) ?? languages.find(option => option.code === 'en');
  const rowCount = batch.split(/\r?\n/).filter(line => line.trim()).length;

  return (
    <dialog ref={dialog} className="capture-dialog" onClose={onClose}
      aria-labelledby="capture-title" aria-describedby="capture-status">
      <div className="dialog-header">
        <h2 id="capture-title">Quick capture</h2>
        <button type="button" className="secondary" onClick={() => dialog.current?.close()} autoFocus>Close</button>
      </div>
      <fieldset className="capture-modes">
        <legend>Capture format</legend>
        <label><input type="radio" name="capture-mode" checked={mode === 'single'} onChange={() => setMode('single')} />Single</label>
        <label><input type="radio" name="capture-mode" checked={mode === 'batch'} onChange={() => setMode('batch')} />Multiple sentences</label>
      </fieldset>
      <div className="capture-field">
        <label htmlFor="capture-language">Language</label>
        <select id="capture-language" value={selected?.id ?? ''} disabled={languages.length === 0}
          onChange={event => setLanguage(event.target.value)}>
          <option value="" disabled>{resource.status === 'loading' ? 'Loading languages…' : 'Select a language'}</option>
          {languages.map(option => <option key={option.id} value={option.id}>{option.label}</option>)}
        </select>
        {resource.status === 'phase' && <small role="status">{pagesPreview ? 'The preview has no language catalog.' : 'The language catalog is unavailable in the current backend phase.'}</small>}
        {['error', 'invalid', 'missing'].includes(resource.status) && <div>
          <p role="alert">Could not load languages.</p>
          <button type="button" className="secondary" onClick={retry}>Retry</button>
        </div>}
      </div>
      {mode === 'single' ? <div className="capture-field">
        <label htmlFor="capture-single">Expression</label>
        <textarea id="capture-single" rows={3} value={single} onChange={event => setSingle(event.target.value)} />
      </div> : <div className="capture-field">
        <label htmlFor="capture-batch">Expressions, one per line</label>
        <textarea id="capture-batch" rows={5} value={batch} aria-describedby="capture-count"
          onChange={event => setBatch(event.target.value)} />
        <small id="capture-count" role="status">{rowCount} / 50 expressions</small>
        {rowCount > 50 && <p role="alert">Split the draft into batches of at most 50 expressions.</p>}
      </div>}
      <p id="capture-status" className="area-state">
        {pagesPreview
          ? 'You can try the draft controls. Drafts stay in this tab until you reload or close it.'
          : 'Preview and save are unavailable in M0. Your draft stays here until you reload the page or sign out.'}
      </p>
      <button type="button" disabled>Preview</button>
    </dialog>
  );
}
