import Link from 'next/link';
import { notFound } from 'next/navigation';
import { Notice, EmptyState, Icon, PageHeader } from '@/components/ui';
import { queryOne } from '@/lib/db';
import { requireUser } from '@/lib/session';
import { isClassroomActive, canAccessClassroom, listClassroomStudents, getAttendance } from '@/lib/queries';
import { getToday, isValidDate, addDays, formatDateTime, formatLongDate } from '@/lib/date';
import { AttendanceForm } from './AttendanceForm';

export const metadata = { title: 'Yoklama' };

export default async function AttendancePage({ params, searchParams }: PageProps<'/attendance/[classId]'>) {
  const k = await requireUser();
  const classroomId = Number((await params).classId);
  const classroom = queryOne<{ name: string }>('SELECT name FROM classes WHERE id = ?', classroomId);
  if (!classroom) notFound();

  const admin = k.role === 'admin';
  const sp = await searchParams;
  const requestedDate = typeof sp.date === 'string' && isValidDate(sp.date) ? sp.date : getToday();
  const earliestDate = admin ? addDays(getToday(), -30) : getToday();
  const date = requestedDate > getToday() || requestedDate < earliestDate ? getToday() : requestedDate;

  const students = listClassroomStudents(classroomId);
  const records = getAttendance(classroomId, date);
  const storedHash = Object.fromEntries(records.map((r) => [r.studentId, r.status]));
  const last = records.map((r) => r.recordedAt).sort().pop();
  const isAuthorized = canAccessClassroom(k, classroomId);

  return (
    <div>
      <PageHeader title={`${classroom.name} · Yoklama`} backHref="/" />
      <div className="mb-3 flex items-center justify-between rounded-card bg-surface px-1 py-1 shadow-card">
        {admin && date > earliestDate ? (
          <Link href={`?date=${addDays(date, -1)}`} aria-label="Önceki gün" className="inline-flex size-11 items-center justify-center rounded-full hover:bg-divider">
            <Icon name="chevronLeft" />
          </Link>
        ) : (
          <span className="size-11" />
        )}
        <span className="font-semibold">{formatLongDate(date)}</span>
        {admin && date < getToday() ? (
          <Link href={`?date=${addDays(date, 1)}`} aria-label="Sonraki gün" className="inline-flex size-11 items-center justify-center rounded-full hover:bg-divider">
            <Icon name="chevronRight" />
          </Link>
        ) : (
          <span className="size-11" />
        )}
      </div>
      {!isClassroomActive(classroomId) ? (
        <Notice tone="warning">Bu sınıf arşivlenmiş bir döneme ait; yoklaması değiştirilemez.</Notice>
      ) : !isAuthorized ? (
        <Notice tone="warning">Bu sınıfın yoklamasını yalnızca sınıf öğretmeni veya yönetici alabilir.</Notice>
      ) : students.length === 0 ? (
        <EmptyState message="Bu sınıfta kayıtlı öğrenci yok." icon="users" />
      ) : (
        <>
          {last ? (
            <div className="mb-3">
              <Notice>Bu yoklama {formatDateTime(last).split(' ')[1]}&apos;de kaydedildi. Değişiklikler güncellenir.</Notice>
            </div>
          ) : null}
          <AttendanceForm
            key={date}
            classroomId={classroomId}
            date={date}
            students={students.map((o) => ({ id: o.id, no: o.studentNumber, firstName: `${o.firstName} ${o.lastName}`, status: storedHash[o.id] ?? 'present' }))}
            isUpdate={records.length > 0}
          />
        </>
      )}
    </div>
  );
}
