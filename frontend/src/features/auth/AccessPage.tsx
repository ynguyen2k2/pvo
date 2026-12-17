import { useEffect, useRef, type FormEvent } from 'react';

export type AccessState = 'checking' | 'unavailable' | 'signed-out';

const headings: Record<AccessState, string> = {
  checking: 'Checking session…',
  unavailable: 'Session unavailable',
  'signed-out': 'Welcome back.',
};

export function AccessPage({ state, busy, message, focusHeading, onLogin, onRetry }: {
  state: AccessState;
  busy: boolean;
  message: string;
  focusHeading: boolean;
  onLogin: (event: FormEvent<HTMLFormElement>) => void;
  onRetry: () => void;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    if (focusHeading) heading.current?.focus();
  }, [focusHeading, state]);

  return (
    <main className="access">
      <header><span className="brand">pvo<span>.</span></span><small>Development · M0</small></header>
      <section aria-labelledby="session-heading">
        <h1 id="session-heading" ref={heading} tabIndex={-1}>{headings[state]}</h1>
        {state === 'unavailable' && <>
          <p>Check your session to continue.</p>
          <button type="button" onClick={onRetry}>Check session again</button>
        </>}
        {state === 'signed-out' && <>
          <p>Sign in to your private vocabulary workspace.</p>
          <form onSubmit={onLogin}>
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
