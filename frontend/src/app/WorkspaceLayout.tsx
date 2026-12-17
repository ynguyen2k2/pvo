import { useEffect, useRef, useState } from 'react';
import { NavLink, Outlet, useLocation } from 'react-router';
import { CaptureDialog } from '../features/capture/CaptureDialog';

export function WorkspaceLayout({ signingOut, message, onSignOut, onUnauthorized }: {
  signingOut: boolean;
  message: string;
  onSignOut: () => void;
  onUnauthorized: () => void;
}) {
  const [captureOpen, setCaptureOpen] = useState(false);
  const location = useLocation();
  const main = useRef<HTMLElement>(null);

  useEffect(() => {
    // A returning search page may have already focused the result that opened the detail.
    if (main.current?.contains(document.activeElement) && document.activeElement !== main.current) return;
    main.current?.querySelector<HTMLElement>('h1')?.focus();
  }, [location.pathname]);

  return (
    <div className="workspace">
      <a className="skip-link" href="#workspace-content">Skip to content</a>
      <header className="workspace-header">
        <span className="brand">pvo<span>.</span></span>
        <div className="workspace-actions">
          <button type="button" onClick={() => setCaptureOpen(true)}>New capture</button>
          <button type="button" className="secondary" onClick={onSignOut} disabled={signingOut}>
            {signingOut ? 'Signing out…' : 'Sign out'}
          </button>
        </div>
      </header>
      <nav className="workspace-nav" aria-label="Workspace">
        <NavLink to="/library">Library</NavLink>
        <NavLink to="/inbox">Inbox</NavLink>
        <NavLink to="/operations">Receipt lookup</NavLink>
      </nav>
      <main ref={main} id="workspace-content" className="workspace-content" tabIndex={-1}>
        <p role="alert" className="message">{message}</p>
        <Outlet />
      </main>
      <CaptureDialog open={captureOpen} onClose={() => setCaptureOpen(false)} onUnauthorized={onUnauthorized} />
    </div>
  );
}
