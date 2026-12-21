import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import { z } from 'zod';

export const themes = ['light', 'dark', 'system'] as const;
export type Theme = typeof themes[number];
type Preferences = { theme: Theme; captureLanguage: string };

export const storageKey = 'pvo.workspace-preferences.v1';
const defaults: Preferences = { theme: 'light', captureLanguage: 'en' };
const preferencesSchema = z.object({
  theme: z.enum(themes).catch(defaults.theme),
  captureLanguage: z.string().regex(/^[a-z]{2,3}(?:-[a-z0-9]{2,8})*$/i).catch(defaults.captureLanguage),
});

export function loadPreferences(): Preferences {
  try {
    const saved = preferencesSchema.safeParse(JSON.parse(localStorage.getItem(storageKey) ?? 'null'));
    return saved.data ?? defaults;
  } catch {
    return defaults;
  }
}

const preferencesSlice = createSlice({
  name: 'preferences',
  initialState: loadPreferences,
  reducers: {
    updatePreferences: (state, action: PayloadAction<Partial<Preferences>>) => ({ ...state, ...action.payload }),
  },
});

export const { updatePreferences } = preferencesSlice.actions;
export const preferencesReducer = preferencesSlice.reducer;
