import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';
import { createRoot } from 'react-dom/client';
import { checkSession, signIn, signOut, type Session } from './auth-api';
import { Workspace } from './workspace';
import './style.css';

type Access =
  | { state: 'checking' | 'unavailable' | 'signed-out' }
  | { state: 'signed-in'; session: Session };

const headings = {
  checking: 'Checking session…',
  unavailable: 'Session unavailable',
  'signed-out': 'Welcome back.',
} satisfies Record<Exclude<Access['state'], 'signed-in'>, string>;

function App() {
  const [access, setAccess] = useState<Access>({ state: 'checking' });
  const [attempt, setAttempt] = useState(0);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const heading = useRef<HTMLHeadingElement>(null);
  const focusAfterAction = useRef(false);

  useEffect(() => {
    if (!focusAfterAction.current) return;
    heading.current?.focus();
    if (access.state !== 'checking') focusAfterAction.current = false;
  }, [access.state]);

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
    return <Workspace session={access.session} signingOut={busy} message={message}
      onSignOut={logout} onUnauthorized={onUnauthorized} focusOnEntry={focusAfterAction.current} />;
  }

  return (
    <main className="access">
      <header><span className="brand">pvo<span>.</span></span><small>Development · M0</small></header>
      <section aria-labelledby="session-heading">
        <h1 id="session-heading" ref={heading} tabIndex={-1}>{headings[access.state]}</h1>
        {access.state === 'unavailable' && <>
          <p>Check your session to continue.</p>
          <button type="button" onClick={retrySession}>Check session again</button>
        </>}
        {access.state === 'signed-out' && <>
          <p>Sign in to your private vocabulary workspace.</p>
          <form onSubmit={login}>
            <label htmlFor="username">Username</label>
            <input id="username" name="username" autoComplete="username" required maxLength={128} />
            <label htmlFor="password">Password</label>
            <input id="password" name="password" type="password" autoComplete="current-password" required maxLength={1024} />
            <button disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</button>
          </form>
        </>}
        <p role="alert" className="message">{message}</p>
      </section>
    </main>
  );
}

createRoot(document.getElementById('root')!).render(<App />);
