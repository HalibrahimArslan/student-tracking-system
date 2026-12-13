'use client';

import { useActionState, useState } from 'react';
import { useServerForm } from '@/hooks/useServerForm';
import { parseWithZod } from '@conform-to/zod/v4';
import { SubmitButton } from '@/components/SubmitButton';
import { FieldError, StickyActionBar, Notice, Card } from '@/components/ui';
import { saveAttendance } from '@/lib/actions/attendance';
import { attendanceSchema } from '@/lib/schemas';
import { ATTENDANCE_STATUSES, type AttendanceStatus } from '@/lib/types';
import { ATTENDANCE_LABELS } from '@/lib/labels';

const STATUS_COLORS: Record<AttendanceStatus, string> = {
  present: 'has-checked:bg-present',
  absent: 'has-checked:bg-absent',
  late: 'has-checked:bg-late',
  excused: 'has-checked:bg-excused',
};
const TEXT_COLOR: Record<AttendanceStatus, string> = { present: 'text-present', absent: 'text-absent', late: 'text-late', excused: 'text-excused' };

type ListRow = { id: number; no: string; firstName: string; status: AttendanceStatus };

/** Tek elle hızlı yoklama: her satırda G / Y / GK / İ, altta tek kaydet butonu. */
export function AttendanceForm({ classroomId, date, students, isUpdate }: { classroomId: number; date: string; students: ListRow[]; isUpdate: boolean }) {
  const [lastResult, action] = useActionState(saveAttendance.bind(null, classroomId, date), undefined);
  const [form] = useServerForm({
    lastResult,
    defaultValue: Object.fromEntries(students.map((student) => [`status-${student.id}`, student.status])),
    onValidate: ({ formData }) => parseWithZod(formData, { schema: attendanceSchema }),
    shouldValidate: 'onBlur',
    shouldRevalidate: 'onInput',
  });
  const [statuses, setStatuses] = useState<Record<number, AttendanceStatus>>(() => Object.fromEntries(students.map((o) => [o.id, o.status])));
  const count = ATTENDANCE_STATUSES.map((x) => [x, Object.values(statuses).filter((v) => v === x).length] as const);

  return (
    <form id={form.id} action={action} onSubmit={form.onSubmit} noValidate>
      <div className="mb-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm font-semibold">
        <span className="text-ink-soft">{students.length} öğrenci</span>
        {count.map(([x, n]) => (
          <span key={x} className={TEXT_COLOR[x]}>
            {n} {ATTENDANCE_LABELS[x].short}
          </span>
        ))}
        <button type="button" className="btn-text ml-auto" onClick={() => setStatuses(Object.fromEntries(students.map((o) => [o.id, 'present' as AttendanceStatus])))}>
          Tümü geldi
        </button>
      </div>
      <Card className="overflow-hidden">
        {students.map((o) => {
          const selected = statuses[o.id];
          return (
            <fieldset key={o.id} className={`flex min-h-15 items-center gap-3 border-b border-divider px-4 py-2 last:border-b-0 md:px-5 ${selected === 'absent' ? 'bg-absent-soft' : ''}`}>
              <legend className="sr-only">{o.firstName}</legend>
              <span className="hidden w-8 shrink-0 text-[13px] text-muted sm:block">{o.no}</span>
              <span className="min-w-0 flex-1 font-medium md:text-[17px]">
                <span className="block truncate">{o.firstName}</span>
                <span className="block truncate text-xs font-normal text-muted sm:hidden">No {o.no}</span>
              </span>
              <div className="flex shrink-0 overflow-hidden rounded-field border border-line">
                {ATTENDANCE_STATUSES.map((x, i) => (
                  <label
                    key={x}
                    title={ATTENDANCE_LABELS[x].label}
                    className={`flex size-11 min-w-11 shrink-0 cursor-pointer items-center justify-center bg-surface text-[13px] font-bold text-muted hover:bg-surface-muted has-checked:text-on-accent has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-primary sm:w-12 lg:w-24 lg:font-semibold ${i ? 'border-l border-line' : ''} ${STATUS_COLORS[x]}`}
                  >
                    <input
                      type="radio"
                      name={`status-${o.id}`}
                      form={form.id}
                      value={x}
                      checked={selected === x}
                      onChange={() => setStatuses((s) => ({ ...s, [o.id]: x }))}
                      className="sr-only"
                      aria-label={`${o.firstName} ${ATTENDANCE_LABELS[x].label}`}
                    />
                    <span className="lg:hidden">{ATTENDANCE_LABELS[x].short}</span>
                    <span className="hidden lg:inline">{ATTENDANCE_LABELS[x].label}</span>
                  </label>
                ))}
              </div>
            </fieldset>
          );
        })}
      </Card>
      {form.errors?.[0] ? (
        <div className="mt-3">
          <Notice tone="danger"><FieldError id={form.errorId}>{form.errors[0]}</FieldError></Notice>
        </div>
      ) : null}
      <StickyActionBar>
        <SubmitButton>{isUpdate ? 'Yoklamayı güncelle' : 'Yoklamayı kaydet'}</SubmitButton>
      </StickyActionBar>
    </form>
  );
}
