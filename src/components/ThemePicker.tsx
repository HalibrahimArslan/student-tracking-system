'use client';

import { useEffect, useId, useState } from 'react';
import { THEME_COLORS, THEME_COOKIE, type ThemePreference } from '@/lib/theme';
import { Icon, type IconName } from './ui';

const OPTIONS: { value: ThemePreference; label: string; icon: IconName }[] = [
  { value: 'system', label: 'Sistem', icon: 'monitor' },
  { value: 'light', label: 'Açık', icon: 'sun' },
  { value: 'dark', label: 'Koyu', icon: 'moon' },
];

/** Remembers the preference for 1 year; the root layout reads it on the next request. */
function saveTheme(preference: ThemePreference) {
  document.cookie = `${THEME_COOKIE}=${preference}; Max-Age=31536000; path=/; SameSite=Lax`;
}

/** Applies the preference without a reload: <html data-theme> drives the CSS, the meta tags drive the browser bar. */
function applyTheme(preference: ThemePreference) {
  const root = document.documentElement;
  if (preference === 'system') delete root.dataset.theme;
  else root.dataset.theme = preference;
  for (const meta of document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]')) {
    const deviceColor = meta.media.includes('dark') ? THEME_COLORS.dark : THEME_COLORS.light;
    meta.content = preference === 'system' ? deviceColor : THEME_COLORS[preference];
  }
}

/**
 * Colour theme choice (Sistem / Açık / Koyu) as a segmented radio group, shown in the account menu.
 * Saved in the `theme` cookie (1 year) so the server renders the right theme on the next visit, with no flash.
 */
export function ThemePicker({ initialPreference }: { initialPreference: ThemePreference }) {
  const [preference, setPreference] = useState(initialPreference);
  const name = useId();

  // The theme-color meta tags are static (follow the device); correct them for an explicit choice.
  useEffect(() => {
    if (initialPreference !== 'system') applyTheme(initialPreference);
  }, [initialPreference]);

  const choose = (value: ThemePreference) => {
    setPreference(value);
    applyTheme(value);
    saveTheme(value);
  };

  return (
    <fieldset className="px-1 pt-1 pb-1.5">
      <legend className="px-1.5 pb-1.5 text-[13px] font-medium text-muted">Görünüm</legend>
      <div className="grid grid-cols-3 gap-1 rounded-field bg-surface-muted p-1">
        {OPTIONS.map((option) => (
          <label key={option.value} className="theme-option">
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={preference === option.value}
              onChange={() => choose(option.value)}
              className="sr-only"
            />
            <Icon name={option.icon} className="size-4 shrink-0" />
            {option.label}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
