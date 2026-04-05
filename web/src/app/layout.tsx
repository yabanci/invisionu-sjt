import type { Metadata } from 'next';
import { NextIntlClientProvider } from 'next-intl';
import { Providers } from './providers';
import { ThemeHydrator } from './theme-hydrator';
import './globals.css';

export const metadata: Metadata = {
  title: 'inVision U — SJT',
  description: 'Situational Judgment Test for leadership assessment',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <head>
        <script
          dangerouslySetInnerHTML={{
            __html: `(function(){try{var t=JSON.parse(localStorage.getItem('theme-store')||'{}');if(t&&t.state&&t.state.theme==='dark'){document.documentElement.classList.add('dark')}}catch(e){}})();`,
          }}
        />
      </head>
      <body>
        <Providers>
          <ThemeHydrator />
          {children}
        </Providers>
      </body>
    </html>
  );
}
