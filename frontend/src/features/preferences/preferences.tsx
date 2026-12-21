import { useEffect } from 'react';
import { useAppDispatch, useAppSelector, useAppStore } from '../../app/store';
import { storageKey, updatePreferences } from './preferences-state';

export { themes, type Theme } from './preferences-state';

export function WorkspaceTheme() {
  const theme = useAppSelector(state => state.preferences.theme);
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);
  return null;
}

export function usePreferences() {
  const store = useAppStore();
  const dispatch = useAppDispatch();
  const preferences = useAppSelector(state => state.preferences);

  function update(change: Parameters<typeof updatePreferences>[0]) {
    dispatch(updatePreferences(change));
    try {
      localStorage.setItem(storageKey, JSON.stringify(store.getState().preferences));
      return true;
    } catch {
      return false;
    }
  }

  return { preferences, update };
}
