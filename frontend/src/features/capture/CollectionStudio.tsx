import { useId, useRef, useState } from 'react';
import { Icon } from '../../app/Icons';
import { WorkspaceMenu } from '../../app/WorkspaceMenu';
import { pagesPreview } from '../../app/runtime';
import { useCaptureLanguages } from '../preferences/SettingsPage';
import { usePreferences } from '../preferences/preferences';

type DraftRow = { id: string; text: string; language: string };
const newRow = () => ({ id: crypto.randomUUID(), text: '', language: '' });
const rowLimit = 50;

export function CollectionStudio() {
  const { languages, resource, retry } = useCaptureLanguages();
  const { preferences, update } = usePreferences();
  const [rows, setRows] = useState<DraftRow[]>(() => [newRow()]);
  const [checkpoint, setCheckpoint] = useState<DraftRow[] | null>(null);
  const [paste, setPaste] = useState('');
  const [status, setStatus] = useState('');
  const defaultId = useId();
  const defaultLanguage = languages.find(option => option.code === preferences.captureLanguage)
    ?? languages.find(option => option.code === 'en');

  function editRow(id: string, change: Partial<Pick<DraftRow, 'text' | 'language'>>) {
    setRows(current => current.map(row => row.id === id ? { ...row, ...change } : row));
  }

  function addPastedRows() {
    const lines = paste.split(/\r?\n/).filter(line => line.trim());
    if (!lines.length) return;
    const ready = rows.filter(row => row.text.trim() || row.language);
    if (ready.length + lines.length > rowLimit) {
      setStatus('A draft can contain up to 50 expressions.');
      return;
    }
    setRows([...ready, ...lines.map(text => ({ ...newRow(), text }))]);
    setPaste('');
    setStatus(`${lines.length} ${lines.length === 1 ? 'row' : 'rows'} added.`);
  }

  return <section className="collection-studio">
    <div className="studio-heading">
      <h1 tabIndex={-1}>Collection Studio</h1>
      <WorkspaceMenu label="Draft management" summary={<Icon name="more" />}>
        <button type="button" onClick={() => { setCheckpoint(rows); setStatus('Draft checkpoint saved for this visit.'); }}>Save draft checkpoint</button>
        <button type="button" disabled={!checkpoint} onClick={() => {
          if (checkpoint && window.confirm('Replace the current draft with the saved checkpoint?')) {
            setRows(checkpoint);
            setStatus('Draft checkpoint restored.');
          }
        }}>Restore draft checkpoint</button>
        <button type="button" disabled={!checkpoint} onClick={() => {
          if (window.confirm('Clear the saved draft checkpoint?')) {
            setCheckpoint(null);
            setStatus('Saved checkpoint cleared.');
          }
        }}>Clear saved checkpoint</button>
      </WorkspaceMenu>
    </div>
    <div className="area-state collection-toolbar">
      <label htmlFor={defaultId}>Default capture language</label>
      <select id={defaultId} value={defaultLanguage?.code ?? ''} disabled={!languages.length}
        onChange={event => setStatus(update({ captureLanguage: event.target.value })
          ? 'Default language saved in this browser.' : 'Default language applied for this visit.')}>
        <option value="" disabled>Choose a language</option>
        {languages.map(language => <option key={language.id} value={language.code}>{language.label}</option>)}
      </select>
      {!pagesPreview && resource.status === 'phase' && <small>The language catalog is unavailable in the current backend phase.</small>}
      {!pagesPreview && ['error', 'invalid', 'missing'].includes(resource.status) &&
        <button type="button" className="secondary" onClick={retry}>Retry loading languages</button>}
    </div>
    <ol className="collection-rows">
      {rows.map((row, index) => <CollectionRow key={row.id} row={row} index={index} languages={languages}
        onChange={change => editRow(row.id, change)}
        onRemove={() => {
          setRows(current => current.length > 1 ? current.filter(item => item.id !== row.id) : [newRow()]);
          setStatus('Draft row removed.');
        }} />)}
    </ol>
    <button type="button" className="secondary" disabled={rows.length >= rowLimit}
      onClick={() => setRows(current => [...current, newRow()])}>Add row</button>
    <details className="area-state studio-paste">
      <summary>Paste expressions</summary>
      <label htmlFor="collection-paste">One expression per line</label>
      <textarea id="collection-paste" rows={4} value={paste} onChange={event => setPaste(event.target.value)} />
      <button type="button" className="secondary" onClick={addPastedRows}>Add lines to collection</button>
    </details>
    <p role="status">{status}</p>
    <p className="description">{pagesPreview
      ? 'Draft rows and checkpoints reset on reload. The public preview does not save vocabulary.'
      : 'Draft rows and checkpoints reset on reload. Capture remains unavailable during M0.'}</p>
  </section>;
}

function CollectionRow({ row, index, languages, onChange, onRemove }: {
  row: DraftRow;
  index: number;
  languages: ReturnType<typeof useCaptureLanguages>['languages'];
  onChange: (change: Partial<Pick<DraftRow, 'text' | 'language'>>) => void;
  onRemove: () => void;
}) {
  const expression = useRef<HTMLTextAreaElement>(null);
  const languageCode = languages.find(language => language.id === row.language)?.code;

  return <li className="collection-row">
    <textarea ref={expression} rows={1} aria-label={`Expression ${index + 1}`} placeholder="Type an expression…"
      value={row.text} onChange={event => onChange({ text: event.target.value })} />
    {languages.length > 0 && <WorkspaceMenu label={`Language for expression ${index + 1}`}
      summary={<><Icon name="language" />{languageCode && <small>{languageCode.toUpperCase()}</small>}</>}>
      <label className="collection-language"><span>Expression language</span>
        <select value={languageCode ? row.language : ''} onChange={event => onChange({ language: event.target.value })}>
          <option value="">Use default</option>
          {languages.map(language => <option key={language.id} value={language.id}>{language.label}</option>)}
        </select>
      </label>
    </WorkspaceMenu>}
    <button type="button" className="secondary collection-icon" disabled={!row.text}
      aria-label={`Clear text in expression ${index + 1}`} onClick={() => { onChange({ text: '' }); expression.current?.focus(); }}>
      <Icon name="clear" />
    </button>
    <button type="button" className="secondary collection-icon" aria-label={`Remove expression ${index + 1}`} onClick={onRemove}>
      <Icon name="trash" />
    </button>
  </li>;
}
