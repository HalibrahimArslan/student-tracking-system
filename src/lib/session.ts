import 'server-only';
import { randomBytes, scryptSync, timingSafeEqual } from 'node:crypto';
import { cookies, headers } from 'next/headers';
import { redirect } from 'next/navigation';
import { queryOne, execute } from './db';
import type { User } from './types';

const SESSION_COOKIE = 'session';
const SESSION_LIFETIME_DAYS = 30;

export function hashPassword(password: string): string {
  const salt = randomBytes(16).toString('hex');
  return `${salt}:${scryptSync(password, salt, 64).toString('hex')}`;
}

export function verifyPassword(password: string, storedHash: string): boolean {
  const [salt, hash] = storedHash.split(':');
  if (!salt || !hash) return false;
  const a = Buffer.from(hash, 'hex');
  const b = scryptSync(password, salt, 64);
  return a.length === b.length && timingSafeEqual(a, b);
}

export function getInstitutionName(): string | null {
  return queryOne<{ institutionName: string }>('SELECT institution_name FROM institution_settings WHERE id = 1')?.institutionName ?? null;
}

export async function createSession(userId: number) {
  const token = randomBytes(32).toString('hex');
  const endDate = new Date(Date.now() + SESSION_LIFETIME_DAYS * 86400_000);
  execute('INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)', token, userId, endDate.toISOString());
  // Yerel ağda (http://10.x.x.x) secure çerez tarayıcıda saklanmaz; yalnızca HTTPS isteklerde işaretle.
  const proto = (await headers()).get('x-forwarded-proto')?.split(',')[0]?.trim();
  (await cookies()).set(SESSION_COOKIE, token, {
    httpOnly: true,
    sameSite: 'lax',
    secure: proto === 'https',
    path: '/',
    expires: endDate,
  });
}

export async function deleteSession() {
  const c = await cookies();
  const token = c.get(SESSION_COOKIE)?.value;
  if (token) execute('DELETE FROM sessions WHERE token = ?', token);
  c.delete(SESSION_COOKIE);
}

/** Giriş yapmış kullanıcı (yoksa null). */
export async function getCurrentUser(): Promise<User | null> {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) return null;
  return (
    queryOne<User>(
      `SELECT k.id, k.first_name, k.last_name, k.username, k.phone, k.role, k.is_active
       FROM sessions o JOIN users k ON k.id = o.user_id
       WHERE o.token = ? AND o.expires_at > ? AND k.is_active = 1`,
      token,
      new Date().toISOString(),
    ) ?? null
  );
}

/** Korumalı sayfa ve eylemler için: oturum yoksa girişe, kurum kurulmamışsa kuruluma yönlendirir. */
export async function requireUser(): Promise<User> {
  if (!getInstitutionName()) redirect('/setup');
  const k = await getCurrentUser();
  if (!k) redirect('/login');
  return k;
}

export async function requireAdmin(): Promise<User> {
  const k = await requireUser();
  if (k.role !== 'admin') redirect('/');
  return k;
}
