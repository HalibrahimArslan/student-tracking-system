'use client';

import { useActionState, useState } from 'react';
import { SubmitButton } from '@/components/SubmitButton';
import { SmsButton } from '@/components/SmsButton';
import { DeliveryReportNotice } from '@/components/DeliveryReportNotice';
import { StickyActionBar, Notice, Card, TextArea, Badge } from '@/components/ui';
import { sendAbsenceWhatsApp } from '@/lib/actions/notification';
import { formatPhone } from '@/lib/validation';
import { ABSENCE_TEMPLATE, fillTemplate, summarizeSms } from '@/lib/sms';
import { formatShortDate } from '@/lib/date';

type Guardian = { id: number; firstName: string; relationship: string; phone: string; receivesSms: boolean };
type StudentAbsence = { id: number; firstName: string; lastResult: string | null; channel: string | null; guardians: Guardian[] };

function statusBadge(lastResult: string | null, channel: string | null) {
  if (!lastResult) return <Badge>Bildirilmedi</Badge>;
  if (lastResult === 'failed') return <Badge tone="danger">Gönderilemedi</Badge>;
  if (channel === 'whatsapp') return <Badge tone="success">WhatsApp ✓</Badge>;
  return <Badge tone="success">SMS açıldı ✓</Badge>;
}

export function AbsenceNotifier({ classroomId, date, institutionName, whatsappEnabled, isAdmin, students }: {
  classroomId: number; date: string; institutionName: string; whatsappEnabled: boolean; isAdmin: boolean; students: StudentAbsence[];
}) {
  const [report, action] = useActionState(sendAbsenceWhatsApp.bind(null, classroomId, date), {});
  const [selection, setSelection] = useState<Record<string, boolean>>(() =>
    Object.fromEntries(students.flatMap((o) => o.guardians.map((v) => [`${o.id}-${v.id}`, v.receivesSms]))),
  );
  const [template, setTemplate] = useState(ABSENCE_TEMPLATE.replace('okula', 'kurumumuza'));
  const message = (o: StudentAbsence) => fillTemplate(template, { studentName: o.firstName, date: formatShortDate(date), institutionName });
  const selected = (o: StudentAbsence) => o.guardians.filter((v) => selection[`${o.id}-${v.id}`]);
  const total = students.reduce((t, o) => t + selected(o).length, 0);

  return (
    <form action={action} className="space-y-3">
      {whatsappEnabled ? (
        <Notice>Mesajlar WhatsApp Business üzerinden, onaylı şablonla otomatik gönderilir.</Notice>
      ) : (
        <>
          <Notice tone="warning">
            WhatsApp ayarlı değil. Her öğrenci için telefonun mesaj uygulaması hazır metinle açılır; Gönder&apos;e siz basarsınız. Bu ekranı telefondan kullanın.
          </Notice>
          <TextArea
            label="Mesaj"
            name="template"
            value={template}
            onChange={(e) => setTemplate(e.target.value)}
            rows={3}
            hint={`Öğrenci adı her mesajda otomatik yazılır · ${summarizeSms(message(students[0]))}`}
          />
          <Card className="bg-primary-soft p-3 text-sm text-primary-ink shadow-none">
            <div className="text-xs font-semibold">Örnek mesaj</div>
            {message(students[0])}
          </Card>
        </>
      )}

      <DeliveryReportNotice report={report} isAdmin={isAdmin} />

      <h2 className="pt-2 text-lg font-semibold">Alıcılar</h2>
      {students.map((o) => (
        <Card key={o.id} className="space-y-2 p-4">
          <div className="flex items-center justify-between gap-2">
            <span className="font-semibold">{o.firstName}</span>
            {statusBadge(o.lastResult, o.channel)}
          </div>
          {o.guardians.length === 0 ? (
            <p className="text-sm text-absent">Kayıtlı veli telefonu yok, bu öğrenci atlanır.</p>
          ) : (
            o.guardians.map((v) => {
              const a = `${o.id}-${v.id}`;
              return (
                <label key={v.id} className={`flex min-h-11 cursor-pointer items-center gap-3 text-sm ${v.receivesSms ? '' : 'opacity-60'}`}>
                  <input
                    type="checkbox"
                    name="guardianIds"
                    value={a}
                    checked={!!selection[a]}
                    onChange={(e) => setSelection((s) => ({ ...s, [a]: e.target.checked }))}
                    className="size-5 accent-primary"
                  />
                  <span>
                    {v.firstName} · {v.relationship} · {formatPhone(v.phone)}
                    {v.receivesSms ? '' : ' (bildirim istemiyor)'}
                  </span>
                </label>
              );
            })
          )}
          {!whatsappEnabled && selected(o).length ? (
            <SmsButton
              recipients={selected(o).map((v) => ({ guardianId: v.id, phone: v.phone }))}
              message={message(o)}
              kind="absence"
              studentId={o.id}
              relatedDate={date}
              opened={!!o.lastResult && o.lastResult !== 'failed'}
            >
              SMS uygulamasını aç ({selected(o).length} veli)
            </SmsButton>
          ) : null}
        </Card>
      ))}

      {whatsappEnabled ? (
        <StickyActionBar>
          <SubmitButton pendingLabel="Gönderiliyor…">
            WhatsApp ile gönder ({total} veli)
          </SubmitButton>
        </StickyActionBar>
      ) : null}
    </form>
  );
}
