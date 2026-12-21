import { createApi, type BaseQueryFn } from '@reduxjs/toolkit/query/react';
import { request, type ApiError, type ApiRequest } from './client';

export type SessionContext = { csrf?: string };

const axiosBaseQuery: BaseQueryFn<ApiRequest & { useCsrf?: boolean }, unknown, ApiError> = (
  { useCsrf, ...config },
  { extra, signal },
) => request({
  ...config,
  csrf: useCsrf ? (extra as SessionContext).csrf : undefined,
}, signal);

export const baseApi = createApi({
  reducerPath: 'pvoApi',
  baseQuery: axiosBaseQuery,
  refetchOnMountOrArgChange: true,
  refetchOnFocus: true,
  refetchOnReconnect: true,
  endpoints: () => ({}),
});
