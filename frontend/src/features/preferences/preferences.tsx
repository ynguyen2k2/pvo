import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';

export const themes = ['light', 'dark', 'system'] as const;
export type Theme = typeof themes[number];
type Preferences = { theme: Theme; captureLanguage: string };

const storageKey = 'pvo.workspace-preferences.v1';
const defaults: Preferences = { theme: 'light', captureLanguage: 'en' };
const isTheme = (value: unknown): value is Theme => themes.some(theme => theme === value);

export function loadPreferences(): Preferences {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? 'null');
    return {
      theme: isTheme(saved?.theme) ? saved.theme : defaults.theme,
      captureLanguage: typeof saved?.captureLanguage === 'string' && /^[a-z]{2,3}(?:-[a-z0-9]{2,8})*$/i.test(saved.captureLanguage)
        ? saved.captureLanguage : defaults.captureLanguage,
    };
  } catch {
    return defaults;
  }
}

const PreferenceContext = createContext<{
  preferences: Preferences;
  update: (change: Partial<Preferences>) => boolean;
} | null>(null);

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [preferences, setPreferences] = useState(loadPreferences);

  useEffect(() => {
    document.documentElement.dataset.theme = preferences.theme;
  }, [preferences.theme]);

  function update(change: Partial<Preferences>) {
    const next = { ...preferences, ...change };
    setPreferences(next);
    try {
      localStorage.setItem(storageKey, JSON.stringify(next));
      return true;
    } catch {
      return false;
    }
  }

  return <PreferenceContext.Provider value={{ preferences, update }}>{children}</PreferenceContext.Provider>;
}

export function usePreferences() {
  const context = useContext(PreferenceContext);
  if (!context) throw new Error('Workspace preferences are unavailable.');
  return context;
}
