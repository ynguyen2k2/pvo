import axios, { type AxiosRequestConfig } from 'axios';
import { z } from 'zod';
import { pagesPreview } from '../app/runtime';

export type ApiError = { status: number | 'NETWORK_ERROR' | 'INVALID_RESPONSE'; code?: string };
export type ApiRequest = {
  url: `/${string}`;
  method?: 'GET' | 'POST';
  params?: AxiosRequestConfig['params'];
  data?: unknown;
  csrf?: string;
  expectedStatus?: 200 | 204;
  schema?: z.ZodType;
};

const errorSchema = z.object({ code: z.string() });
const client = axios.create({
  baseURL: '/api/v1',
  allowAbsoluteUrls: false,
  withCredentials: true,
  headers: { 'Cache-Control': 'no-store' },
});

export async function request<T = unknown>(
  { csrf, expectedStatus = 200, schema, ...config }: ApiRequest,
  signal?: AbortSignal,
): Promise<{ data: T } | { error: ApiError }> {
  if (pagesPreview) return { error: { status: 'NETWORK_ERROR' } };
  try {
    const response = await client.request<unknown>({
      ...config,
      signal,
      headers: csrf === undefined ? undefined : { 'X-CSRF-Token': csrf },
    });
    if (response.status !== expectedStatus) return { error: { status: 'INVALID_RESPONSE' } };
    if (expectedStatus === 204) return { data: null as T };
    if (schema) {
      const parsed = schema.safeParse(response.data);
      return parsed.success ? { data: parsed.data as T } : { error: { status: 'INVALID_RESPONSE' } };
    }
    if (!response.data || typeof response.data !== 'object') return { error: { status: 'INVALID_RESPONSE' } };
    return { data: response.data as T };
  } catch (error) {
    if (!axios.isAxiosError(error) || !error.response) return { error: { status: 'NETWORK_ERROR' } };
    const parsed = errorSchema.safeParse(error.response.data);
    return { error: { status: error.response.status, code: parsed.data?.code } };
  }
}
