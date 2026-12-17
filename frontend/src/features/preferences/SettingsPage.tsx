import { useState } from 'react';
import { useApiQuery } from '../../api/query';
import { pagesPreview } from '../../app/runtime';
import { sampleCatalog } from '../../preview/sample-data';
import { getCatalog } from '../capture/api';
import { useWorkspaceSession } from '../auth/workspace-session';
import { themes, usePreferences, type Theme } from './preferences';

export function useCaptureLanguages(enabled = true) {
  const { onUnauthorized } = useWorkspaceSession();
  const { resource, retry } = useApiQuery({
    key: ['catalog'], load: getCatalog, enabled: enabled && !pagesPreview, onUnauthorized,
  });
  const languages = pagesPreview ? sampleCatalog.languages : resource.status === 'ready' ? resource.data.languages : [];
  return { languages, resource, retry };
}

export function SettingsPage({ languagesOnly = false }: { languagesOnly?: boolean }) {
  const { preferences, update } = usePreferences();
  const { languages, resource, retry } = useCaptureLanguages();
  const [status, setStatus] = useState('');
  const captureLanguage = languages.find(language => language.code === preferences.captureLanguage)
    ?? languages.find(language => language.code === 'en');

  function save(change: Parameters<typeof update>[0]) {
    setStatus(update(change) ? 'Saved in this browser.' : 'Applied for this visit. Browser storage is unavailable.');
  }

  return <section className="settings-page">
    <h1 tabIndex={-1}>{languagesOnly ? 'Languages' : 'Settings'}</h1>
    {!languagesOnly && <section className="area-state preference-panel">
      <h2>Appearance</h2>
      <label htmlFor="pvo-theme">Theme</label>
      <select id="pvo-theme" value={preferences.theme} onChange={event => save({ theme: event.target.value as Theme })}>
        {themes.map(theme => <option key={theme} value={theme}>{theme === 'system' ? 'Follow device' : theme === 'light' ? 'Light' : 'Dark'}</option>)}
      </select>
    </section>}
    <section className="area-state preference-panel">
      {!languagesOnly && <h2>Languages</h2>}
      <label htmlFor="pvo-capture-language">Default capture language</label>
      <select id="pvo-capture-language" value={captureLanguage?.code ?? ''} disabled={!languages.length}
        onChange={event => save({ captureLanguage: event.target.value })}>
        <option value="" disabled>{resource.status === 'loading' ? 'Loading languages…' : 'Choose a language'}</option>
        {languages.map(language => <option key={language.id} value={language.code}>{language.label}</option>)}
      </select>
      {!pagesPreview && resource.status === 'phase' && <small>The language catalog is unavailable in the current backend phase.</small>}
      {!pagesPreview && ['error', 'invalid', 'missing'].includes(resource.status) &&
        <button type="button" className="secondary" onClick={retry}>Retry loading languages</button>}
    </section>
    <p role="status">{status}</p>
  </section>;
}
