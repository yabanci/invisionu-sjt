import { useAuthStore } from './auth';
import type { User } from '@/lib/api';

jest.mock('@/lib/api', () => ({
  setAccessToken: jest.fn(),
}));

// Reset zustand store between tests
beforeEach(() => {
  useAuthStore.setState({ user: null, accessToken: null, _hasHydrated: false });
});

describe('auth store', () => {
  it('initial state has null user and token', () => {
    const state = useAuthStore.getState();
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
  });

  it('setAuth sets user and token', () => {
    const user: User = { id: '1', email: 'a@b.com', role: 'candidate', locale: 'en', name: 'Test' };
    useAuthStore.getState().setAuth(user, 'tok-123');
    const state = useAuthStore.getState();
    expect(state.user).toEqual(user);
    expect(state.accessToken).toBe('tok-123');
  });

  it('clearAuth resets to null', () => {
    const user: User = { id: '1', email: 'a@b.com', role: 'candidate', locale: 'en', name: 'Test' };
    useAuthStore.getState().setAuth(user, 'tok-123');
    useAuthStore.getState().clearAuth();
    const state = useAuthStore.getState();
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
  });
});
