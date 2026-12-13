import Link from 'next/link';
import { PageHeader, Icon, type IconName } from '@/components/ui';
import { getInstitutionName, requireAdmin } from '@/lib/session';
import { getActivePeriod, getInstitutionOverview } from '@/lib/queries';
import { formatShortDate } from '@/lib/date';
import { isWhatsAppEnabled } from '@/lib/whatsapp';

export const metadata = { title: 'Kurum' };

type MenuItem = { href: string; title: string; subtitle: string; icon: IconName };
type MenuGroup = { title: string; items: MenuItem[] };

export default async function InstitutionPage() {
  await requireAdmin();
  const period = getActivePeriod();
  const overview = getInstitutionOverview(period.id);
  const whatsApp = isWhatsAppEnabled();

  const stats: { href: string; label: string; value: string }[] = [
    { href: '/admin/student-status', label: 'Aktif öğrenci', value: String(overview.activeStudentCount) },
    { href: '/admin/classes', label: 'Sınıf', value: String(overview.classroomCount) },
    { href: '/admin/teachers', label: 'Öğretmen', value: String(overview.teacherCount) },
  ];

  const groups: MenuGroup[] = [
    {
      title: 'Öğrenciler ve sınıflar',
      items: [
        { href: '/admin/student-status', title: 'Öğrenci durumu', subtitle: 'Devam oranları, filtreler, CSV', icon: 'chart' },
        { href: '/admin/classes', title: 'Sınıflar', subtitle: countText(overview.classroomCount, 'sınıf', 'Sınıf ekle, öğretmen ata'), icon: 'layers' },
        { href: '/admin/schools', title: 'Okullar', subtitle: countText(overview.schoolCount, 'okul', 'Okul adlarını düzelt, birleştir'), icon: 'building' },
      ],
    },
    {
      title: 'Eğitim',
      items: [
        { href: '/admin/periods', title: 'Dönemler', subtitle: 'Aktif dönem, yeni döneme geçiş, arşiv', icon: 'calendar' },
        { href: '/admin/teachers', title: 'Öğretmenler', subtitle: countText(overview.teacherCount, 'öğretmen', 'Hesap aç, şifre sıfırla'), icon: 'users' },
        { href: '/admin/subjects', title: 'Dersler', subtitle: countText(overview.subjectCount, 'ders', 'Matematik, Türkçe…'), icon: 'book' },
      ],
    },
    {
      title: 'Kurum ve hesap',
      items: [
        { href: '/admin/whatsapp', title: 'WhatsApp', subtitle: whatsApp ? 'Bağlı · ayarlar, bağlantı testi' : 'Bağlı değil · bilgileri girin', icon: 'phone' },
        { href: '/admin/notifications', title: 'Bildirim geçmişi', subtitle: 'WhatsApp ve SMS kayıtları', icon: 'message' },
        { href: '/admin/settings', title: 'Kurum ayarları', subtitle: 'Kurum adı, KVKK', icon: 'settings' },
        { href: '/profile', title: 'Profilim', subtitle: 'Şifre değiştir, çıkış', icon: 'user' },
      ],
    },
  ];

  return (
    <div>
      <PageHeader title="Kurum yönetimi" subtitle={getInstitutionName() ?? undefined} />

      {/* Overview: active period plus the counts an admin checks first; every tile opens its screen. */}
      <section aria-label="Kurum özeti" className="grid grid-cols-3 gap-2 sm:gap-3 md:grid-cols-4">
        <Link
          href="/admin/periods"
          className="card col-span-3 flex flex-col justify-between gap-3 bg-primary p-4 text-on-accent transition-colors hover:bg-primary-dark md:col-span-1"
        >
          <span className="flex items-center gap-2 text-sm font-medium text-on-accent/80">
            <Icon name="calendar" className="size-4" />
            Aktif dönem
          </span>
          <span>
            <span className="block truncate text-lg/6 font-bold">{period.name}</span>
            <span className="block text-sm text-on-accent/80 tabular-nums">
              {formatShortDate(period.startDate)} – {formatShortDate(period.endDate)}
            </span>
          </span>
        </Link>
        {stats.map((s) => (
          <Link key={s.href} href={s.href} className="card flex min-w-0 flex-col justify-between gap-2 p-3 transition-shadow hover:shadow-md sm:gap-3 sm:p-4">
            <span className="truncate text-[13px] font-medium text-muted sm:text-sm">{s.label}</span>
            <span className="text-2xl/7 font-bold text-ink tabular-nums sm:text-3xl/8">{s.value}</span>
          </Link>
        ))}
      </section>

      {/* Parent notification channel: the one setting that changes how every message goes out. */}
      <Link
        href="/admin/whatsapp"
        className={`mt-3 flex min-h-14 items-center gap-3 rounded-card px-4 py-3 transition-colors ${
          whatsApp ? 'bg-present-soft hover:bg-present-soft/70' : 'bg-late-soft hover:bg-late-soft/70'
        }`}
      >
        <span className={`flex size-9 shrink-0 items-center justify-center rounded-full bg-surface ${whatsApp ? 'text-present' : 'text-late'}`}>
          <Icon name={whatsApp ? 'message' : 'alert'} className="size-5" />
        </span>
        <span className="min-w-0 flex-1">
          <span className={`block font-semibold ${whatsApp ? 'text-present-ink' : 'text-late-ink'}`}>
            {whatsApp ? 'Veli bildirimleri WhatsApp ile gidiyor' : 'Veli bildirimleri SMS ile gidiyor'}
          </span>
          <span className={`block text-sm ${whatsApp ? 'text-present-ink' : 'text-late-ink'}`}>
            {whatsApp ? 'Onaylı şablonlarla otomatik gönderilir.' : 'WhatsApp bağlanırsa mesajlar otomatik gönderilir.'}
          </span>
        </span>
        <span className={`hidden shrink-0 text-sm font-semibold sm:inline ${whatsApp ? 'text-present-ink' : 'text-late-ink'}`}>
          {whatsApp ? 'Ayarlar' : 'WhatsApp’ı bağla'}
        </span>
        <Icon name="chevronRight" className={`size-4 shrink-0 ${whatsApp ? 'text-present-ink' : 'text-late-ink'}`} />
      </Link>

      <div className="mt-6 grid gap-6 lg:grid-cols-3 lg:gap-4">
        {groups.map((g, i) => (
          <section key={g.title} aria-labelledby={`menu-group-${i}`}>
            <h2 id={`menu-group-${i}`} className="mb-2 px-1 text-sm font-semibold text-muted">
              {g.title}
            </h2>
            <ul className="card overflow-hidden">
              {g.items.map((m) => (
                <li key={m.href} className="border-b border-divider last:border-b-0">
                  <Link href={m.href} className="group flex min-h-16 items-center gap-3 px-4 py-3 hover:bg-surface-muted">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-field bg-primary-soft text-primary transition-colors group-hover:bg-primary group-hover:text-on-accent">
                      <Icon name={m.icon} className="size-5" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate font-semibold text-ink">{m.title}</span>
                      <span className="block truncate text-[13px] text-muted">{m.subtitle}</span>
                    </span>
                    <Icon name="chevronRight" className="size-4 shrink-0 text-muted transition-transform group-hover:translate-x-0.5" />
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  );
}

/** "8 sınıf" when there are some, the how-to hint when the list is still empty. */
function countText(count: number, noun: string, emptyHint: string): string {
  return count > 0 ? `${count} ${noun}` : emptyHint;
}
