import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import { Navigate, useLocation } from 'react-router';
import { checkSession, signIn, signOut, type Session } from '../features/auth/api';
import { AccessPage, type AccessState } from '../features/auth/AccessPage';
import { WorkspaceRoutes } from './WorkspaceRoutes';
import { workspacePath } from './routes';

type Access =
  | { state: AccessState }
  | { state: 'signed-in'; session: Session };

export function App() {
  const location = useLocation();
  const [access, setAccess] = useState<Access>({ state: 'checking' });
  const [attempt, setAttempt] = useState(0);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const focusAfterAction = useRef(false);

  useEffect(() => {
    const controller = new AbortController();
    checkSession(controller.signal).then((session) => {
      if (controller.signal.aborted) return;
      setAccess(session ? { state: 'signed-in', session } : { state: 'signed-out' });
    }).catch(() => {
      if (!controller.signal.aborted) setAccess({ state: 'unavailable' });
    });
    return () => controller.abort();
  }, [attempt]);

  const onUnauthorized = useCallback(() => {
    focusAfterAction.current = true;
    setAccess({ state: 'signed-out' });
    setMessage('Your session expired. Sign in again.');
  }, []);

  function retrySession() {
    focusAfterAction.current = true;
    setMessage('');
    setAccess({ state: 'checking' });
    setAttempt((previous) => previous + 1);
  }

  async function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const form = event.currentTarget;
    const values = new FormData(form);
    const username = values.get('username');
    const password = values.get('password');
    const passwordField = form.elements.namedItem('password');
    if (typeof username !== 'string' || typeof password !== 'string' || !(passwordField instanceof HTMLInputElement)) return;

    setBusy(true);
    setMessage('');
    try {
      const result = await signIn({ username, password });
      if (result.session) {
        focusAfterAction.current = true;
        setAccess({ state: 'signed-in', session: result.session });
      } else if (result.status === 401) {
        setMessage('Username or password not accepted.');
        passwordField.focus();
      } else if (result.status === 429) {
        setMessage('Too many attempts. Try again later.');
        passwordField.focus();
      } else {
        setMessage('Sign-in is temporarily unavailable.');
        passwordField.focus();
      }
    } catch {
      focusAfterAction.current = true;
      setAccess({ state: 'unavailable' });
      setMessage('Sign-in could not be confirmed.');
    } finally {
      passwordField.value = '';
      setBusy(false);
    }
  }

  async function logout() {
    if (access.state !== 'signed-in' || busy) return;
    setBusy(true);
    setMessage('');
    try {
      const result = await signOut(access.session);
      if (result === 'signed-out') {
        focusAfterAction.current = true;
        setAccess({ state: 'signed-out' });
      } else if (result === 'check-session') {
        focusAfterAction.current = true;
        setAccess({ state: 'unavailable' });
        setMessage('Your session changed. Check your session before signing out again.');
      } else {
        setMessage('Sign-out could not be confirmed.');
      }
    } catch {
      focusAfterAction.current = true;
      setAccess({ state: 'unavailable' });
      setMessage('Sign-out could not be confirmed.');
    } finally {
      setBusy(false);
    }
  }

  if (access.state === 'signed-in') {
    return <WorkspaceRoutes session={access.session} signingOut={busy} message={message}
      onSignOut={logout} onUnauthorized={onUnauthorized} />;
  }

  if (access.state === 'signed-out' && location.pathname !== '/login') {
    return <Navigate to="/login" replace state={{ returnTo: workspacePath(location.pathname) }} />;
  }

  return <AccessPage state={access.state} busy={busy} message={message}
    focusHeading={focusAfterAction.current} onLogin={login} onRetry={retrySession} />;
}
