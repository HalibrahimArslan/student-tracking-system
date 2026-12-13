// Colour theme preference. Shared by the server (root layout reads the cookie) and the client (ThemePicker writes it).

export const THEME_PREFERENCES = ['system', 'light', 'dark'] as const;
export type ThemePreference = (typeof THEME_PREFERENCES)[number];

export const THEME_COOKIE = 'theme';

/** Browser UI colour (status bar, PWA title bar): the page background of each theme. */
export const THEME_COLORS = { light: '#f9fafb', dark: '#0d1117' } as const;

export function parseThemePreference(value: string | undefined): ThemePreference {
  return value === 'light' || value === 'dark' ? value : 'system';
}
