import Link from 'next/link';
import { Notice, EmptyState, Card, Badge, PageHeader } from '@/components/ui';
import { queryAll, queryOne } from '@/lib/db';
import { Pagination } from '@/components/Pagination';
import { getPageInfo, parsePage } from '@/lib/pagination';
import { formatPhone } from '@/lib/validation';
import { requireAdmin } from '@/lib/session';
import { DELIVERY_RESULT_LABELS, NOTIFICATION_TYPE_LABELS } from '@/lib/labels';
import { formatDateTime } from '@/lib/date';
import { isWhatsAppEnabled } from '@/lib/whatsapp';

export const metadata = { title: 'Bildirim geçmişi' };

type NotificationType = keyof typeof NOTIFICATION_TYPE_LABELS;

export default async function NotificationHistoryPage({ searchParams }: PageProps<'/admin/notifications'>) {
  await requireAdmin();
  const sp = await searchParams;
  const type = (Object.keys(NOTIFICATION_TYPE_LABELS) as NotificationType[]).find((t) => t === sp.type);
  const where = type ? 'WHERE b.type = ?' : '';
  const whereArgs = type ? [type] : [];
  const total = queryOne<{ total: number }>(`SELECT COUNT(*) AS total FROM notifications b ${where}`, ...whereArgs)!.total;
  const pageInfo = getPageInfo(total, parsePage(sp.page));
  const rows = queryAll<{ id: number; sentAt: string; type: NotificationType; channel: string; result: string; error: string | null; message: string; phone: string; guardian: string | null; student: string | null; sender: string | null }>(
    `SELECT b.id, b.sent_at, b.type, b.channel, b.result, b.error, b.message, b.phone,
       v.first_name || ' ' || v.last_name AS guardian, o.first_name || ' ' || o.last_name AS student, k.first_name || ' ' || k.last_name AS sender
     FROM notifications b LEFT JOIN guardians v ON v.id = b.guardian_id LEFT JOIN students o ON o.id = b.student_id
     LEFT JOIN users k ON k.id = b.sender_id
     ${where} ORDER BY b.id DESC LIMIT ? OFFSET ?`,
    ...whereArgs,
    pageInfo.limit,
    pageInfo.offset,
  );
  return (
    <div>
      <PageHeader title="Bildirim geçmişi" subtitle="En yeni kayıt en üstte" backHref="/admin" />
      <div className="mb-3 space-y-2">
        {!isWhatsAppEnabled() ? (
          <Notice tone="warning">
            WhatsApp bağlı değil; yeni bildirimler SMS uygulamasıyla gönderilir.{' '}
            <Link href="/admin/whatsapp" className="font-medium underline">
              WhatsApp ayarları
            </Link>
          </Notice>
        ) : null}
        <Notice>SMS ile açılan mesajların veliye ulaşıp ulaşmadığı bilinemez; yalnızca mesajın açıldığı kaydedilir. WhatsApp ile gidenlerde gönderimin kabul edildiği görünür.</Notice>
      </div>
      <nav className="mb-3 flex flex-wrap gap-2" aria-label="Tür">
        {[{ k: undefined, name: 'Tümü' }, ...(Object.keys(NOTIFICATION_TYPE_LABELS) as NotificationType[]).map((k) => ({ k, name: NOTIFICATION_TYPE_LABELS[k] }))].map((x) => (
          <Link key={x.name} href={x.k ? `?type=${x.k}` : '?'} className={`chip ${type === x.k ? 'border-primary bg-primary text-on-accent' : ''}`}>
            {x.name}
          </Link>
        ))}
      </nav>
      {total === 0 ? (
        <EmptyState message="Henüz bildirim kaydı yok." icon="message" />
      ) : (
        <Card className="overflow-hidden">
          {rows.map((b) => (
            <details key={b.id} className="border-b border-divider px-4 py-3 last:border-b-0">
              <summary className="flex cursor-pointer list-none flex-col gap-1">
                <span className="flex items-center justify-between gap-2">
                  <span className="truncate text-sm font-medium">
                    {b.guardian ?? formatPhone(b.phone)}
                    {b.student ? ` · ${b.student}` : ''}
                  </span>
                  <Badge tone={b.type === 'absence' ? 'danger' : 'info'}>{NOTIFICATION_TYPE_LABELS[b.type]}</Badge>
                </span>
                <span className="text-xs text-muted">
                  {formatDateTime(b.sentAt)} · {b.sender ?? '—'} · {b.channel === 'whatsapp' ? 'WhatsApp' : 'SMS'} · {DELIVERY_RESULT_LABELS[b.result as keyof typeof DELIVERY_RESULT_LABELS] ?? b.result}
                </span>
              </summary>
              <p className="mt-2 text-sm">{b.message}</p>
              {b.error ? <p className="mt-1 text-xs text-absent">{b.error}</p> : null}
            </details>
          ))}
        </Card>
      )}
      <Pagination pageInfo={pageInfo} path="/admin/notifications" searchParams={sp} noun="bildirim" />
    </div>
  );
}
