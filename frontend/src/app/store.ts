import { configureStore } from '@reduxjs/toolkit';
import { useDispatch, useSelector, useStore } from 'react-redux';
import { baseApi, type SessionContext } from '../api/base-api';
import { preferencesReducer } from '../features/preferences/preferences-state';

export function createAppStore(session: SessionContext = {}) {
  return configureStore({
    reducer: {
      [baseApi.reducerPath]: baseApi.reducer,
      preferences: preferencesReducer,
    },
    middleware: getDefaultMiddleware => getDefaultMiddleware({
      thunk: { extraArgument: session },
    }).concat(baseApi.middleware),
    devTools: false,
  });
}

export type AppStore = ReturnType<typeof createAppStore>;
export type RootState = ReturnType<AppStore['getState']>;
export const useAppDispatch = useDispatch.withTypes<AppStore['dispatch']>();
export const useAppSelector = useSelector.withTypes<RootState>();
export const useAppStore = useStore.withTypes<AppStore>();

export function clearWorkspace(store: AppStore) {
  for (const query of store.dispatch(baseApi.util.getRunningQueriesThunk())) query.abort();
  for (const mutation of store.dispatch(baseApi.util.getRunningMutationsThunk())) mutation.abort();
  store.dispatch(baseApi.util.resetApiState());
}
