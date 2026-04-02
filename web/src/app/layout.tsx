import type { Metadata } from 'next';
import { NextIntlClientProvider } from 'next-intl';
import { Providers } from './providers';
import './globals.css';

export const metadata: Metadata = {
  title: 'inVision U — SJT',
  description: 'Situational Judgment Test for leadership assessment',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
