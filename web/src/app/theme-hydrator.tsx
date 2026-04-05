'use client';

import { useEffect } from 'react';
import { useThemeStore } from '@/store/theme';

export function ThemeHydrator() {
  const { theme, _hasHydrated } = useThemeStore();

  useEffect(() => {
    if (_hasHydrated) {
      document.documentElement.classList.toggle('dark', theme === 'dark');
    }
  }, [theme, _hasHydrated]);

  return null;
}
