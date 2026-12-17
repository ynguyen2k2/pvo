import { useEffect, useRef, useState } from 'react';
import { Link, NavLink, Outlet, useLocation } from 'react-router';
import { CaptureDialog } from '../features/capture/CaptureDialog';
import { usePreferences } from '../features/preferences/preferences';
import type { Profile } from '../features/profile/ProfilePage';
import { Icon } from './Icons';
import { WorkspaceMenu } from './WorkspaceMenu';
import { pagesPreview } from './runtime';

export function WorkspaceLayout({ signingOut, message, onSignOut }: {
  signingOut?: boolean;
  message?: string;
  onSignOut?: () => void;
}) {
  const [captureOpen, setCaptureOpen] = useState(false);
  const [profile, setProfile] = useState<Profile>(() => pagesPreview
    ? { name: 'Alex Nguyen', email: 'alex.nguyen@example.com' } : { name: 'Workspace owner', email: '' });
  const { preferences, update } = usePreferences();
  const [appearanceStatus, setAppearanceStatus] = useState('');
  const location = useLocation();
  const main = useRef<HTMLElement>(null);

  useEffect(() => {
    // A returning search page may have already focused the result that opened the detail.
    if (main.current?.contains(document.activeElement) && document.activeElement !== main.current) return;
    main.current?.querySelector<HTMLElement>('h1')?.focus();
  }, [location.pathname]);

  return (
    <div className="workspace">
      <a className="skip-link" href="#workspace-content" onClick={event => {
        event.preventDefault();
        main.current?.focus();
      }}>Skip to content</a>
      <header className="workspace-header">
        <span className="brand">pvo<span>.</span></span>
        <div className="workspace-actions">
          <button type="button" onClick={() => setCaptureOpen(true)}>New capture</button>
          <button type="button" className="secondary appearance-toggle" aria-label="Toggle light and dark appearance"
            onClick={() => {
              const dark = preferences.theme === 'dark'
                || (preferences.theme === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
              const next = dark ? 'light' : 'dark';
              setAppearanceStatus(update({ theme: next }) ? `${dark ? 'Light' : 'Dark'} appearance saved.`
                : 'Appearance applied for this visit. Browser storage is unavailable.');
            }}>
            <Icon key={preferences.theme} name={preferences.theme === 'dark' ? 'moon' : 'sun'} />
          </button>
          <WorkspaceMenu label="Account" summary={<Icon name="user" />}>
            <div className="account-identity"><strong>{profile.name}</strong>{profile.email && <small>{profile.email}</small>}</div>
            <Link to="/profile">Profile</Link>
            <Link to="/settings">Settings</Link>
            {onSignOut && <button type="button" onClick={onSignOut} disabled={signingOut}>
              {signingOut ? 'Signing out…' : 'Sign out'}
            </button>}
          </WorkspaceMenu>
        </div>
      </header>
      <nav className="workspace-nav" aria-label="Workspace">
        <NavLink to="/library">Library</NavLink>
        <NavLink to="/inbox">Inbox</NavLink>
        <NavLink to="/collection">Collection Studio</NavLink>
        <NavLink to="/vocabulary">Vocabulary</NavLink>
        <NavLink to="/operations">Receipt lookup</NavLink>
        <WorkspaceMenu label="More workspace options" summary={<><Icon name="more" /> More</>}>
          <Link to="/languages">Languages</Link>
          <Link to="/settings">Settings</Link>
        </WorkspaceMenu>
      </nav>
      <main ref={main} id="workspace-content" className="workspace-content" tabIndex={-1}>
        {pagesPreview && <aside className="area-state">Public preview with sample vocabulary. Browser preferences can be saved.</aside>}
        <p role="alert" className="message">{message}</p>
        <p className="visually-hidden" role="status">{appearanceStatus}</p>
        <Outlet context={{ profile, setProfile }} />
      </main>
      <CaptureDialog open={captureOpen} onClose={() => setCaptureOpen(false)} />
    </div>
  );
}
