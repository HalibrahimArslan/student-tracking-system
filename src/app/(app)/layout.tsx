import { AppNavigation, type NavItem } from '@/components/AppNavigation';
import { requireUser, getInstitutionName } from '@/lib/session';
import { getActivePeriod, countPendingAttendance } from '@/lib/queries';
import { getToday, formatLongDate, formatMonthYearRange } from '@/lib/date';
import { AppToaster } from '@/components/AppToaster';
import { readFlash } from '@/lib/flash';
import { cookies } from 'next/headers';
import { THEME_COOKIE, parseThemePreference } from '@/lib/theme';

export default async function AppLayout({ children }: LayoutProps<'/'>) {
  const k = await requireUser();
  const admin = k.role === 'admin';
  const today = getToday();
  const period = getActivePeriod();
  const navItems: NavItem[] = [
    { href: '/', label: admin ? 'Panel' : 'Bugün', icon: 'home' },
    { href: '/students', label: 'Öğrenciler', icon: 'users' },
    { href: '/lessons', label: 'Dersler', icon: 'book' },
    { href: '/announcements', label: 'Duyurular', icon: 'megaphone' },
    admin ? { href: '/admin', label: 'Kurum', icon: 'building' } : { href: '/profile', label: 'Profil', icon: 'user' },
  ];
  return (
    <div className="min-h-dvh">
      <a href="#icerik" className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-field focus:bg-surface focus:px-4 focus:py-2 focus:shadow">
        İçeriğe geç
      </a>
      <AppNavigation
        items={navItems}
        institutionName={getInstitutionName() ?? ''}
        periodName={period.name}
        periodRange={{ label: formatMonthYearRange(period.startDate, period.endDate), shortLabel: formatMonthYearRange(period.startDate, period.endDate, true) }}
        userName={`${k.firstName} ${k.lastName}`}
        isAdmin={admin}
        todayLabel={formatLongDate(today)}
        pendingAttendanceCount={countPendingAttendance(k, today)}
        themePreference={parseThemePreference((await cookies()).get(THEME_COOKIE)?.value)}
      >
        <main id="icerik" className="min-w-0 flex-1 px-4 pt-4 pb-[calc(6rem+env(safe-area-inset-bottom))] md:px-0 md:pt-3 md:pb-12">
          {children}
        </main>
      </AppNavigation>
      <AppToaster flash={await readFlash()} />
    </div>
  );
}
