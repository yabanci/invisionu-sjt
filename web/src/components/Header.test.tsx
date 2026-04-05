import { render, screen } from '@testing-library/react';
import { Header } from './Header';
import { useAuthStore } from '@/store/auth';
import type { User } from '@/lib/api';

jest.mock('next/navigation', () => ({
  useRouter: () => ({ push: jest.fn() }),
}));

jest.mock('next/link', () => {
  return ({ children, href }: { children: React.ReactNode; href: string }) => (
    <a href={href}>{children}</a>
  );
});

jest.mock('next-intl', () => ({
  useLocale: () => 'en',
}));

jest.mock('@/navigation', () => ({
  usePathname: () => '/',
  useRouter: () => ({ replace: jest.fn() }),
  locales: ['en', 'kk', 'ru'] as const,
  localeLabels: { en: 'EN', kk: 'KZ', ru: 'RU' },
}));

jest.mock('@/store/auth');
jest.mock('@/store/theme', () => ({
  useThemeStore: () => ({ theme: 'light', toggle: jest.fn() }),
}));

const mockUseAuthStore = useAuthStore as unknown as jest.Mock;

function renderWithAuth(user: User | null) {
  mockUseAuthStore.mockReturnValue({
    user,
    clearAuth: jest.fn(),
  });
  return render(<Header />);
}

describe('Header', () => {
  beforeEach(() => {
    mockUseAuthStore.mockClear();
  });

  it('shows logo', () => {
    renderWithAuth(null);
    expect(screen.getByText('iU')).toBeInTheDocument();
    expect(screen.getByText('inVision U')).toBeInTheDocument();
  });

  it('shows Sign In and Get Started when no user', () => {
    renderWithAuth(null);
    expect(screen.getAllByText('Sign In').length).toBeGreaterThanOrEqual(1);
    expect(screen.getAllByText('Get Started').length).toBeGreaterThanOrEqual(1);
  });

  it('shows user initials when logged in', () => {
    renderWithAuth({ id: '1', email: 'john@test.com', role: 'candidate', locale: 'en', name: 'John Doe' });
    expect(screen.getAllByText('JD').length).toBeGreaterThanOrEqual(1);
  });

  it('shows My Portal for candidate role', () => {
    renderWithAuth({ id: '1', email: 'a@b.com', role: 'candidate', locale: 'en', name: 'Test' });
    expect(screen.getAllByText('My Portal').length).toBeGreaterThanOrEqual(1);
  });

  it('shows Dashboard for committee role', () => {
    renderWithAuth({ id: '1', email: 'a@b.com', role: 'committee', locale: 'en', name: 'Test' });
    expect(screen.getAllByText('Dashboard').length).toBeGreaterThanOrEqual(1);
  });

  it('shows Admin for admin role', () => {
    renderWithAuth({ id: '1', email: 'a@b.com', role: 'admin', locale: 'en', name: 'Test' });
    expect(screen.getAllByText('Admin').length).toBeGreaterThanOrEqual(1);
  });
});
