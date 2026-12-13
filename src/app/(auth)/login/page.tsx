import { redirect } from 'next/navigation';
import { Icon } from '@/components/ui';
import { getInstitutionName, getCurrentUser } from '@/lib/session';
import { LoginForm } from './LoginForm';

export const metadata = { title: 'Giriş' };

export default async function LoginPage() {
  const institution = getInstitutionName();
  if (!institution) redirect('/setup');
  if (await getCurrentUser()) redirect('/');
  return (
    <>
      <div className="mb-8 flex flex-col items-center gap-3 text-center">
        <span className="inline-flex size-16 items-center justify-center rounded-2xl bg-primary text-on-accent">
          <Icon name="graduationCap" className="size-9" />
        </span>
        <h1 className="text-2xl font-bold">Öğrenci Takip</h1>
        <p className="text-sm text-muted">{institution}</p>
      </div>
      <LoginForm />
    </>
  );
}
