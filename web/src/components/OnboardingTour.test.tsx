import { render, screen, waitFor, act } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { OnboardingTour } from './OnboardingTour';

const mockGetPreferences = jest.fn();
const mockMarkOnboardingSeen = jest.fn();

jest.mock('@/lib/api', () => ({
  getPreferences: (...args: unknown[]) => mockGetPreferences(...args),
  markOnboardingSeen: (...args: unknown[]) => mockMarkOnboardingSeen(...args),
}));

afterEach(() => {
  jest.clearAllMocks();
});

describe('OnboardingTour', () => {
  it('renders nothing when onboarding_seen is true', async () => {
    mockGetPreferences.mockResolvedValue({ blind_mode: false, onboarding_seen: true });

    const { container } = render(<OnboardingTour role="candidate" />);

    await waitFor(() => {
      expect(mockGetPreferences).toHaveBeenCalled();
    });
    expect(container.innerHTML).toBe('');
  });

  it('shows first step tooltip when onboarding_seen is false', async () => {
    mockGetPreferences.mockResolvedValue({ blind_mode: false, onboarding_seen: false });

    render(<OnboardingTour role="candidate" />);

    await waitFor(() => {
      expect(screen.getByText('Welcome to your portal')).toBeInTheDocument();
    });
    expect(screen.getByText('This is your home base for the entire assessment process.')).toBeInTheDocument();
  });

  it('shows correct steps for candidate role', async () => {
    mockGetPreferences.mockResolvedValue({ blind_mode: false, onboarding_seen: false });

    render(<OnboardingTour role="candidate" />);

    await waitFor(() => {
      expect(screen.getByText('Welcome to your portal')).toBeInTheDocument();
    });
    // Candidate first step should be portal-welcome
    expect(screen.queryByText('This is the candidate dashboard')).not.toBeInTheDocument();
  });

  it('shows correct steps for committee role', async () => {
    mockGetPreferences.mockResolvedValue({ blind_mode: false, onboarding_seen: false });

    render(<OnboardingTour role="committee" />);

    await waitFor(() => {
      expect(screen.getByText('This is the candidate dashboard')).toBeInTheDocument();
    });
    expect(screen.queryByText('Welcome to your portal')).not.toBeInTheDocument();
  });

  it('Skip button calls markOnboardingSeen and hides the tour', async () => {
    mockGetPreferences.mockResolvedValue({ blind_mode: false, onboarding_seen: false });
    mockMarkOnboardingSeen.mockResolvedValue(undefined);

    render(<OnboardingTour role="candidate" />);

    await waitFor(() => {
      expect(screen.getByText('Skip')).toBeInTheDocument();
    });

    await act(async () => {
      await userEvent.click(screen.getByText('Skip'));
    });

    expect(mockMarkOnboardingSeen).toHaveBeenCalledTimes(1);
    await waitFor(() => {
      expect(screen.queryByText('Welcome to your portal')).not.toBeInTheDocument();
    });
  });

  it('renders nothing when getPreferences rejects', async () => {
    mockGetPreferences.mockRejectedValue(new Error('network'));

    const { container } = render(<OnboardingTour role="candidate" />);

    await waitFor(() => {
      expect(mockGetPreferences).toHaveBeenCalled();
    });
    expect(container.innerHTML).toBe('');
  });
});
