import type { Metadata, Viewport } from 'next';
import { Inter } from 'next/font/google';
import { connection } from 'next/server';
import { cookies } from 'next/headers';
import { ServiceWorkerRegistrar } from '@/components/ServiceWorkerRegistrar';
import { THEME_COLORS, THEME_COOKIE, parseThemePreference } from '@/lib/theme';
import './globals.css';

const inter = Inter({ variable: '--font-inter', subsets: ['latin', 'latin-ext'] });

export const metadata: Metadata = {
  title: { default: 'Öğrenci Takip', template: '%s · Öğrenci Takip' },
  description: 'Dershaneler için yoklama, veli bildirimi, ders takibi ve duyurular.',
  applicationName: 'Öğrenci Takip',
  appleWebApp: { capable: true, title: 'Öğrenci Takip', statusBarStyle: 'default' },
  formatDetection: { telephone: false },
};

export const viewport: Viewport = {
  // Static so pages can prerender; ThemePicker corrects it when the user picks a theme other than the device's.
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: THEME_COLORS.light },
    { media: '(prefers-color-scheme: dark)', color: THEME_COLORS.dark },
  ],
  width: 'device-width',
  initialScale: 1,
  viewportFit: 'cover',
};

export default async function RootLayout({ children }: LayoutProps<'/'>) {
  // Tüm sayfalar veritabanını okur: derleme sırasında değil, her istekte çalışsınlar.
  await connection();
  // `system` leaves data-theme off so the CSS follows the device (globals.css).
  const theme = parseThemePreference((await cookies()).get(THEME_COOKIE)?.value);
  return (
    <html lang="tr" data-theme={theme === 'system' ? undefined : theme} className={`${inter.variable} h-full antialiased`}>
      <body className="min-h-full">
        {children}
        <ServiceWorkerRegistrar />
      </body>
    </html>
  );
}
