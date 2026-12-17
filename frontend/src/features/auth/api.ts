import type { operations } from '../../api/generated';
import { request } from '../../api/client';

type LoginRequest = operations['login']['requestBody']['content']['application/json'];
export type Session = operations['getSession']['responses'][200]['content']['application/json'];

function isSession(value: unknown): value is Session {
  return typeof value === 'object' && value !== null
    && ['ownerId', 'csrfToken', 'expiresAt', 'idleExpiresAt'].every(
      (key) => typeof (value as Record<string, unknown>)[key] === 'string',
    );
}

async function readSession(response: Response) {
  if (response.status !== 200) return null;
  const body: unknown = await response.json();
  if (!isSession(body)) throw new Error('Invalid session response');
  return body;
}

export async function checkSession(signal: AbortSignal) {
  const response = await request('/auth/session', { signal });
  if (response.status === 401) return null;
  if (!response.ok) throw new Error('Session lookup failed');
  const session = await readSession(response);
  if (!session) throw new Error('Unexpected session status');
  return session;
}

export async function signIn(credentials: LoginRequest) {
  const response = await request('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(credentials),
  });
  return { status: response.status, session: await readSession(response) };
}

export async function signOut(session: Session) {
  const headers: operations['logout']['parameters']['header'] = {
    'X-CSRF-Token': session.csrfToken,
  };
  const response = await request('/auth/logout', { method: 'POST', headers });
  if (response.status === 204 || response.status === 401) return 'signed-out';
  if (response.status === 403) {
    const error: Partial<operations['logout']['responses'][403]['content']['application/json']> | null =
      await response.json().catch(() => null);
    if (error?.code === 'CSRF_FAILED') return 'check-session';
  }
  return 'unconfirmed';
}
