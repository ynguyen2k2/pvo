import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import { Navigate, useLocation } from 'react-router';
import { authApi, loginSchema, signIn, type Session } from '../features/auth/api';
import { AccessPage, type AccessState } from '../features/auth/AccessPage';
import { WorkspaceRoutes } from './WorkspaceRoutes';
import { workspacePath } from './routes';
import { clearWorkspace, createAppStore, type AppStore } from './store';

type Access =
  | { state: AccessState }
  | { state: 'signed-in'; ownerId: string; store: AppStore };

function signedIn(session: Session): Access {
  return { state: 'signed-in', ownerId: session.ownerId, store: createAppStore({ csrf: session.csrfToken }) };
}

export function App() {
  const location = useLocation();
  const [access, setAccess] = useState<Access>({ state: 'checking' });
  const [attempt, setAttempt] = useState(0);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const focusAfterAction = useRef(false);
  const loginRequest = useRef<AbortController | null>(null);
  const signingOut = useRef(false);

  useEffect(() => () => loginRequest.current?.abort(), []);

  useEffect(() => {
    const store = createAppStore();
    const lookup = store.dispatch(authApi.endpoints.getSession.initiate(undefined, { subscribe: false }));
    let active = true;
    void lookup.then(result => {
      if (!active) return;
      if (result.data) setAccess(signedIn(result.data));
      else if (result.error && 'status' in result.error && result.error.status === 401) {
        setAccess({ state: 'signed-out' });
      } else {
        setAccess({ state: 'unavailable' });
      }
      clearWorkspace(store);
    });
    return () => {
      active = false;
      clearWorkspace(store);
    };
  }, [attempt]);

  const onUnauthorized = useCallback(() => {
    if (signingOut.current) return;
    focusAfterAction.current = true;
    setAccess({ state: 'signed-out' });
    setMessage('Your session expired. Sign in again.');
  }, []);

  function retrySession() {
    focusAfterAction.current = true;
    setMessage('');
    setAccess({ state: 'checking' });
    setAttempt(previous => previous + 1);
  }

  async function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (loginRequest.current) return;
    const form = event.currentTarget;
    const values = new FormData(form);
    const credentials = loginSchema.safeParse({ username: values.get('username'), password: values.get('password') });
    const passwordField = form.elements.namedItem('password');
    if (!(passwordField instanceof HTMLInputElement)) return;
    if (!credentials.success) {
      setMessage('Enter your username and password.');
      return;
    }

    const controller = new AbortController();
    loginRequest.current = controller;
    setBusy(true);
    setMessage('');
    try {
      const result = await signIn(credentials.data, controller.signal);
      if (controller.signal.aborted) return;
      if ('data' in result) {
        focusAfterAction.current = true;
        setAccess(signedIn(result.data));
      } else if (result.error.status === 401) {
        setMessage('Username or password not accepted.');
        passwordField.focus();
      } else if (result.error.status === 429) {
        setMessage('Too many attempts. Try again later.');
        passwordField.focus();
      } else if (typeof result.error.status === 'number') {
        setMessage('Sign-in is temporarily unavailable.');
        passwordField.focus();
      } else {
        focusAfterAction.current = true;
        setAccess({ state: 'unavailable' });
        setMessage('Sign-in could not be confirmed.');
      }
    } finally {
      passwordField.value = '';
      loginRequest.current = null;
      if (!controller.signal.aborted) setBusy(false);
    }
  }

  async function logout() {
    if (access.state !== 'signed-in' || signingOut.current) return;
    signingOut.current = true;
    setBusy(true);
    setMessage('');
    const logoutRequest = access.store.dispatch(authApi.endpoints.logout.initiate(undefined, { track: false }));
    try {
      const result = await logoutRequest;
      const error = result.error;
      if (!error || ('status' in error && error.status === 401)) {
        focusAfterAction.current = true;
        setAccess({ state: 'signed-out' });
      } else if ('status' in error && error.status === 403 && error.code === 'CSRF_FAILED') {
        focusAfterAction.current = true;
        setAccess({ state: 'unavailable' });
        setMessage('Your session changed. Check your session before signing out again.');
      } else {
        if (!('status' in error) || typeof error.status !== 'number') {
          focusAfterAction.current = true;
          setAccess({ state: 'unavailable' });
        }
        setMessage('Sign-out could not be confirmed.');
      }
    } finally {
      signingOut.current = false;
      setBusy(false);
    }
  }

  if (access.state === 'signed-in') {
    return <WorkspaceRoutes key={access.ownerId} store={access.store} signingOut={busy} message={message}
      onSignOut={logout} onUnauthorized={onUnauthorized} />;
  }

  if (access.state === 'signed-out' && location.pathname !== '/login') {
    return <Navigate to="/login" replace state={{ returnTo: workspacePath(location.pathname) }} />;
  }

  return <AccessPage state={access.state} busy={busy} message={message}
    focusHeading={focusAfterAction.current} onLogin={login} onRetry={retrySession} />;
}
