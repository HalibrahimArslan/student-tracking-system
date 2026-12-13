'use client';

import { useActionState } from 'react';
import { useServerForm } from '@/hooks/useServerForm';
import { parseWithZod } from '@conform-to/zod/v4';
import { saveLessonLog } from '@/lib/actions/lesson';
import { lessonLogSchema } from '@/lib/schemas';
import type { LessonLog } from '@/lib/types';
import { DateField } from './DateField';
import { SubmitButton } from './SubmitButton';
import { FieldError, TextField, StickyActionBar, ChipGroup, Card, SwitchField, TextArea } from './ui';

export function LessonForm({ lesson, classrooms, subjects, today, previousTopic, readOnly }: {
  lesson?: LessonLog;
  classrooms: { id: number; name: string }[];
  subjects: { id: number; name: string }[];
  today: string;
  previousTopic?: string | null;
  readOnly?: boolean;
}) {
  const [lastResult, action] = useActionState(saveLessonLog.bind(null, lesson?.id ?? null), undefined);
  const [form, fields] = useServerForm({
    lastResult,
    defaultValue: {
      date: lesson?.date ?? today,
      classroomId: lesson ? String(lesson.classroomId) : '',
      subjectId: lesson ? String(lesson.subjectId) : '',
      lessonNumber: lesson ? String(lesson.lessonNumber) : '',
      topic: lesson?.topic ?? '',
      notes: lesson?.notes ?? '',
      homework: lesson?.homework ?? '',
      notifyHomework: false,
    },
    onValidate: ({ formData }) => parseWithZod(formData, { schema: lessonLogSchema }),
    shouldValidate: 'onBlur',
    shouldRevalidate: 'onInput',
  });
  return (
    <form id={form.id} action={action} onSubmit={form.onSubmit} className="space-y-4" noValidate>
      <fieldset disabled={readOnly} className="space-y-4">
        <Card className="space-y-4 p-4">
          <DateField label="Tarih" field={fields.date} max={today} className="max-w-52" />
          <ChipGroup label="Sınıf" field={fields.classroomId} options={classrooms.map((classroom) => ({ label: classroom.name, value: classroom.id }))} />
          <ChipGroup label="Ders" field={fields.subjectId} options={subjects.map((subject) => ({ label: subject.name, value: subject.id }))} />
          <ChipGroup label="Ders saati" field={fields.lessonNumber} options={[1, 2, 3, 4, 5, 6, 7, 8].map((n) => ({ label: `${n}.`, value: n }))} />
        </Card>
        <Card className="space-y-4 p-4">
          {previousTopic ? <p className="text-sm text-muted">Geçen dersin konusu: {previousTopic}</p> : null}
          <TextField label="İşlenen konu" field={fields.topic} maxLength={120} />
          <TextArea label="Açıklama (isteğe bağlı)" field={fields.notes} maxLength={1000} rows={3} />
          <TextArea label="Ödev (isteğe bağlı)" field={fields.homework} maxLength={500} rows={3} />
          <SwitchField label="Ödev varsa kaydettikten sonra velilere bildir" field={fields.notifyHomework} />
        </Card>
      </fieldset>
      <FieldError id={form.errorId}>{form.errors?.[0]}</FieldError>
      {!readOnly ? (
        <StickyActionBar>
          <SubmitButton>Kaydet</SubmitButton>
        </StickyActionBar>
      ) : null}
    </form>
  );
}
