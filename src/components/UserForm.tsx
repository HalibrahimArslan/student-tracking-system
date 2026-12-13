'use client';

import { useActionState } from 'react';
import { useServerForm } from '@/hooks/useServerForm';
import { parseWithZod } from '@conform-to/zod/v4';
import { formatPhone } from '@/lib/validation';
import { saveUser } from '@/lib/actions/institution';
import { userSchema } from '@/lib/schemas';
import type { User } from '@/lib/types';
import { SubmitButton } from './SubmitButton';
import { FieldError, ChipGroup, Card, StickyActionBar, SwitchField, TextField } from './ui';

export function UserForm({ user, isSelf }: { user?: User; isSelf: boolean }) {
  const [lastResult, action] = useActionState(saveUser.bind(null, user?.id ?? null), undefined);
  const schema = userSchema(user?.id ?? null, isSelf);
  const [form, fields] = useServerForm({
    lastResult,
    defaultValue: {
      firstName: user?.firstName ?? '',
      lastName: user?.lastName ?? '',
      username: user?.username ?? '',
      phone: user?.phone ? formatPhone(user.phone) : '',
      role: user?.role ?? 'teacher',
      password: '',
      isActive: user ? !!user.isActive : true,
    },
    onValidate: ({ formData }) => parseWithZod(formData, { schema }),
    shouldValidate: 'onBlur',
    shouldRevalidate: 'onInput',
  });
  return (
    <form id={form.id} action={action} onSubmit={form.onSubmit} className="space-y-4" noValidate>
      <Card className="space-y-4 p-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <TextField label="Ad" field={fields.firstName} />
          <TextField label="Soyad" field={fields.lastName} />
        </div>
        <TextField label="Kullanıcı adı" field={fields.username} autoCapitalize="none" autoCorrect="off" spellCheck={false} autoComplete="off" />
        <TextField label="Cep telefonu (isteğe bağlı)" field={fields.phone} type="tel" placeholder="örn. 05XX XXX XX XX" />
        <TextField
          label={user ? 'Yeni şifre' : 'Şifre'}
          field={fields.password}
          type="text"
          autoComplete="new-password"
          hint={user ? 'Boş bırakırsanız şifre değişmez.' : 'En az 8 karakter. Öğretmene iletin; Profil sayfasından değiştirebilir.'}
        />
        {!isSelf ? (
          <>
            <ChipGroup
              label="Rol"
              field={fields.role}
              options={[
                { label: 'Öğretmen', value: 'teacher' },
                { label: 'Yönetici', value: 'admin' },
              ]}
            />
            <SwitchField label="Hesap aktif" field={fields.isActive} />
          </>
        ) : null}
      </Card>
      <FieldError id={form.errorId}>{form.errors?.[0]}</FieldError>
      <StickyActionBar>
        <SubmitButton>Kaydet</SubmitButton>
      </StickyActionBar>
    </form>
  );
}
