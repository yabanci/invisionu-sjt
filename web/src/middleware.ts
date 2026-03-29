import createMiddleware from 'next-intl/middleware';

export default createMiddleware({
  locales: ['ru', 'en', 'kk'],
  defaultLocale: 'ru',
});

export const config = {
  matcher: ['/((?!api|_next|.*\\..*).*)'],
};
