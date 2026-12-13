'use client';

import type { ReactNode } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Icon, type IconName } from './ui';
import { UserMenu } from './UserMenu';
import type { ThemePreference } from '@/lib/theme';
import { StudentSearchMenu } from './StudentSearchMenu';

export type NavItem = { href: string; label: string; icon: IconName };

/** Up to two initials from the first and last word of a name, Turkish casing (i → İ). */
function getInitials(name: string) {
  const words = name.trim().split(/\s+/).filter(Boolean);
  const letters = words.length > 1 ? [words[0][0], words[words.length - 1][0]] : [words[0]?.[0] ?? ''];
  return letters.join('').toLocaleUpperCase('tr-TR');
}

/**
 * Period chip: "Dönem Aralık 2026 – Eylül 2027" in plain text (compact on phones: "Ara 2026 – Eyl 2027").
 * Falls back to the period name when no range is given. Admins get a link to period management; teachers see plain text.
 */
function PeriodChip({ periodName, range, isAdmin, compact = false }: { periodName: string; range?: { label: string; shortLabel: string }; isAdmin: boolean; compact?: boolean }) {
  const text = range ? (compact ? range.shortLabel : range.label) : periodName;
  const content = (
    <>
      {!compact ? <Icon name="calendar" className="size-4 text-muted" /> : null}
      {!compact ? <span className="text-muted">Dönem</span> : null}
      <span className="tabular-nums">{text}</span>
      {/* The chevron glyph sits in the middle of its 16px box; the negative margins pull it in so the visible
          space matches the calendar side (14px to the edge, 8px to the text). */}
      {isAdmin ? <Icon name="chevronRight" className="-mr-1 -ml-1 size-4 text-muted" /> : null}
    </>
  );
  const label = `Aktif dönem: ${periodName}${range ? `, ${range.label}` : ''}`;
  return isAdmin ? (
    <Link href="/admin/periods" className="period-chip period-chip-link" aria-label={`${label}. Dönemleri yönet`}>
      {content}
    </Link>
  ) : (
    <span className="period-chip" title={label}>
      {content}
    </span>
  );
}

function isActive(path: string, href: string) {
  return href === '/' ? path === '/' : path === href || path.startsWith(`${href}/`);
}

/**
 * App shell. Tablet and desktop: identity strip (institution, period chip, today's status, account menu)
 * on the page background and a floating pill rail on the left, with the page filling the remaining width.
 * Phones: thin identity bar on top and a bottom tab bar.
 */
export function AppNavigation({
  items,
  institutionName,
  periodName,
  periodRange,
  userName,
  isAdmin,
  todayLabel,
  pendingAttendanceCount = 0,
  themePreference,
  children,
}: {
  items: NavItem[];
  institutionName: string;
  /** Name of the active period, shown under the institution name. */
  periodName: string;
  /** Month-year range of the active period for the period chip, e.g. "Aralık 2026 – Eylül 2027" and "Ara 2026 – Eyl 2027". */
  periodRange?: { label: string; shortLabel: string };
  userName: string;
  /** Admins get a period chip that links to period management; teachers see it as plain text. */
  isAdmin: boolean;
  /** Today's date for the header, e.g. "11 Aralık Cuma". Hidden when omitted. */
  todayLabel?: string;
  /** Classes (visible to this user) still waiting for today's attendance. */
  pendingAttendanceCount?: number;
  /** Saved colour theme choice, for the picker in the account menu. */
  themePreference: ThemePreference;
  children: ReactNode;
}) {
  const path = usePathname();
  const initials = getInitials(userName);
  const roleLabel = isAdmin ? 'Kurum yöneticisi' : 'Öğretmen';
  const pendingLabel = pendingAttendanceCount > 0 ? `${pendingAttendanceCount} sınıf yoklama bekliyor` : null;
  return (
    <>
      {/* Phone: covers the status-bar area so content scrolling under the sticky page header stays hidden. */}
      <div aria-hidden="true" className="fixed inset-x-0 top-0 z-20 h-[env(safe-area-inset-top)] bg-surface-muted md:hidden" />

      {/* Phone: thin identity bar under the safe area; scrolls away with the page. */}
      <header className="pt-[env(safe-area-inset-top)] md:hidden">
        <div className="flex h-13 items-center gap-2 pr-1.5 pl-4">
          <Link href="/" className="flex min-w-0 flex-1 items-center rounded-field">
            <span className="min-w-0">
              <span className="block truncate text-xl/6.5 font-extrabold tracking-[-0.02em] text-ink">{institutionName}</span>
              {pendingLabel ? (
                <span className="flex items-center gap-1.5 truncate text-xs font-medium text-late">
                  <span aria-hidden="true" className="size-1.5 shrink-0 rounded-full bg-late" />
                  {pendingLabel}
                </span>
              ) : null}
            </span>
          </Link>
          <PeriodChip periodName={periodName} range={periodRange} isAdmin={isAdmin} compact />
          <UserMenu variant="avatar" userName={userName} initials={initials} roleLabel={roleLabel} themePreference={themePreference} />
        </div>
      </header>

      {/* Tablet and desktop: identity + period | today's status (xl+) + account menu. Student search lives in the rail. */}
      <header className="mx-auto hidden w-full max-w-[1680px] items-center gap-4 px-6 pt-5 pb-3 md:flex">
        <div className="flex min-w-0 items-center gap-3">
          {/* Institution name first and largest; the period chip ("Dönem 26/27") sits to its right. */}
          <Link href="/" className="flex min-w-0 items-center rounded-field">
            <span className="truncate text-[26px]/8 font-extrabold tracking-[-0.025em] text-ink">{institutionName}</span>
          </Link>
          <span aria-hidden="true" className="h-5 w-px shrink-0 bg-line" />
          <PeriodChip periodName={periodName} range={periodRange} isAdmin={isAdmin} />
        </div>
        <div className="ml-auto flex shrink-0 items-center gap-3">
          {pendingLabel ? (
            <Link href="/#sinif-yoklamalari" className="today-status today-status-pending hidden xl:inline-flex">
              <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-late" />
              {pendingLabel}
            </Link>
          ) : todayLabel ? (
            <span className="today-status hidden xl:inline-flex">
              <Icon name="calendar" className="size-4 text-muted" />
              {todayLabel}
            </span>
          ) : null}
          <UserMenu variant="pill" userName={userName} initials={initials} roleLabel={roleLabel} themePreference={themePreference} />
        </div>
      </header>

      <div className="mx-auto flex w-full max-w-[1680px] items-start md:gap-6 md:px-6">
        <nav
          aria-label="Ana menü"
          className="sticky top-5 z-30 hidden w-[96px] shrink-0 flex-col items-center gap-2 rounded-[48px] bg-surface px-2 py-4 shadow-[0_4px_20px_rgba(17,24,39,0.08)] md:flex"
        >
          <StudentSearchMenu />
          <span aria-hidden="true" className="my-0.5 h-px w-10 bg-divider" />
          {items.map((item) => {
            const active = isActive(path, item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={active ? 'page' : undefined}
                className="group flex w-full flex-col items-center gap-1.5 rounded-3xl py-1 focus-visible:outline-2 focus-visible:outline-primary"
              >
                <span
                  className={`inline-flex size-[52px] items-center justify-center rounded-full transition-colors duration-150 ${
                    active
                      ? 'bg-primary text-on-accent shadow-[0_4px_12px_rgba(29,78,216,0.35)]'
                      : 'bg-surface-muted text-ink group-hover:bg-primary-soft group-hover:text-primary'
                  }`}
                >
                  <Icon name={item.icon} className="size-6" />
                </span>
                <span className={`text-xs/4 font-semibold ${active ? 'text-primary' : 'text-ink group-hover:text-primary'}`}>{item.label}</span>
              </Link>
            );
          })}
        </nav>
        {children}
      </div>

      <nav
        aria-label="Ana menü"
        className="fixed inset-x-0 bottom-0 z-20 grid border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] md:hidden"
        style={{ gridTemplateColumns: `repeat(${items.length}, minmax(0, 1fr))` }}
      >
        {items.map((item) => {
          const active = isActive(path, item.href);
          return (
            <Link
              key={item.href}
              href={item.href}
              aria-current={active ? 'page' : undefined}
              className={`flex h-16 flex-col items-center justify-center gap-1 text-xs font-semibold ${active ? 'text-primary' : 'text-muted'}`}
            >
              <Icon name={item.icon} className="size-6" />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </>
  );
}
