import { z } from 'zod';
import type { operations } from '../../api/generated';
import { baseApi } from '../../api/base-api';
import { request } from '../../api/client';

type LoginRequest = operations['login']['requestBody']['content']['application/json'];
export type Session = operations['getSession']['responses'][200]['content']['application/json'];

export const loginSchema = z.object({
  username: z.string().min(1),
  password: z.string().min(1),
}) satisfies z.ZodType<LoginRequest>;

const sessionSchema = z.object({
  ownerId: z.string().min(1),
  csrfToken: z.string().min(1),
  expiresAt: z.string(),
  idleExpiresAt: z.string(),
  recentAuthUntil: z.string().optional(),
}) satisfies z.ZodType<Session>;

export const authApi = baseApi.injectEndpoints({
  endpoints: build => ({
    getSession: build.query<Session, void>({
      query: () => ({ url: '/auth/session', schema: sessionSchema }),
      keepUnusedDataFor: 0,
    }),
    logout: build.mutation<null, void>({
      query: () => ({ url: '/auth/logout', method: 'POST', useCsrf: true, expectedStatus: 204 }),
    }),
  }),
});

// Keep the password out of Redux actions, including thunk metadata.
export function signIn(data: LoginRequest, signal: AbortSignal) {
  return request<Session>({ url: '/auth/login', method: 'POST', data, schema: sessionSchema }, signal);
}
