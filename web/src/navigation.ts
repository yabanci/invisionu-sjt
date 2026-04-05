import { createNavigation } from 'next-intl/navigation';

export const locales = ['en', 'kk', 'ru'] as const;
export type Locale = (typeof locales)[number];

export const localeLabels: Record<Locale, string> = {
  en: 'EN',
  kk: 'KZ',
  ru: 'RU',
};

export const { Link, redirect, usePathname, useRouter } =
  createNavigation({ locales, defaultLocale: 'en', localePrefix: 'as-needed' });
