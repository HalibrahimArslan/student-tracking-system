'use client';

import { useEffect, useId, useRef, useState } from 'react';
import Link from 'next/link';
import { logOut } from '@/lib/actions/session';
import { Icon } from './ui';
import { ThemePicker } from './ThemePicker';
import type { ThemePreference } from '@/lib/theme';

/**
 * Account menu in the app header: initials avatar button that opens Profile, the colour theme picker and Log out.
 * Disclosure pattern: `aria-expanded` on the button; Escape, an outside click or moving focus away closes it.
 */
export function UserMenu({
  userName,
  initials,
  roleLabel,
  variant,
  themePreference,
}: {
  userName: string;
  initials: string;
  roleLabel: string;
  /** `pill`: avatar + name (tablet/desktop). `avatar`: 44px avatar-only button (phone). */
  variant: 'pill' | 'avatar';
  themePreference: ThemePreference;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const panelId = useId();

  useEffect(() => {
    if (!isOpen) return;
    const isOutside = (target: EventTarget | null) => !(target instanceof Node && rootRef.current?.contains(target));
    const onPointerDown = (e: PointerEvent) => {
      if (isOutside(e.target)) setIsOpen(false);
    };
    const onFocusIn = (e: FocusEvent) => {
      if (isOutside(e.target)) setIsOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setIsOpen(false);
        buttonRef.current?.focus();
      }
    };
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('focusin', onFocusIn);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('focusin', onFocusIn);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [isOpen]);

  return (
    <div ref={rootRef} className="relative shrink-0">
      <button
        ref={buttonRef}
        type="button"
        aria-expanded={isOpen}
        aria-controls={panelId}
        aria-label={variant === 'avatar' ? `Hesap menüsü: ${userName}` : undefined}
        onClick={() => setIsOpen((open) => !open)}
        className={variant === 'pill' ? 'user-menu-pill' : 'user-menu-avatar'}
      >
        <span className="avatar" aria-hidden="true">
          {initials}
        </span>
        {variant === 'pill' ? (
          <>
            <span className="truncate text-sm font-semibold text-ink">{userName}</span>
            <Icon name="chevronDown" className={`size-4 shrink-0 text-muted transition-transform motion-reduce:transition-none ${isOpen ? 'rotate-180' : ''}`} />
          </>
        ) : null}
      </button>

      <div id={panelId} hidden={!isOpen} className="user-menu-panel">
        <div className="border-b border-divider px-2.5 pt-2 pb-2.5">
          <div className="truncate text-sm font-semibold text-ink">{userName}</div>
          <div className="text-[13px] text-muted">{roleLabel}</div>
        </div>
        <Link href="/profile" className="menu-item mt-1" onClick={() => setIsOpen(false)}>
          <Icon name="user" className="size-5 text-muted" /> Profil
        </Link>
        <div className="my-1 border-y border-divider py-1">
          <ThemePicker initialPreference={themePreference} />
        </div>
        <form action={logOut}>
          <button type="submit" className="menu-item w-full text-absent hover:bg-absent-soft">
            <Icon name="logOut" className="size-5" /> Çıkış yap
          </button>
        </form>
      </div>
    </div>
  );
}
