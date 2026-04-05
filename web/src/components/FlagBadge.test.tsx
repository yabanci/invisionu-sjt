import { render, screen } from '@testing-library/react';
import { FlagBadge } from './FlagBadge';

describe('FlagBadge', () => {
  it('renders note text', () => {
    render(<FlagBadge severity="low" note="Minor inconsistency detected" />);
    expect(screen.getByText('Minor inconsistency detected')).toBeInTheDocument();
  });

  it('renders severity label', () => {
    render(<FlagBadge severity="high" note="Critical issue" />);
    expect(screen.getByText('high')).toBeInTheDocument();
  });

  it('has correct color class for low severity', () => {
    const { container } = render(<FlagBadge severity="low" note="note" />);
    const badge = container.firstChild as HTMLElement;
    expect(badge.className).toContain('border-amber-200');
    expect(badge.className).toContain('bg-amber-50');
    expect(badge.className).toContain('text-amber-700');
  });

  it('has correct color class for medium severity', () => {
    const { container } = render(<FlagBadge severity="medium" note="note" />);
    const badge = container.firstChild as HTMLElement;
    expect(badge.className).toContain('border-orange-200');
    expect(badge.className).toContain('bg-orange-50');
    expect(badge.className).toContain('text-orange-700');
  });

  it('has correct color class for high severity', () => {
    const { container } = render(<FlagBadge severity="high" note="note" />);
    const badge = container.firstChild as HTMLElement;
    expect(badge.className).toContain('border-red-200');
    expect(badge.className).toContain('bg-red-50');
    expect(badge.className).toContain('text-red-700');
  });
});
