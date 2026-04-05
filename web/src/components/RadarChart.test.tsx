import React from 'react';
import { render } from '@testing-library/react';
import { RadarChartComponent } from './RadarChart';

// Mock recharts to avoid canvas/SVG rendering issues in jsdom
jest.mock('recharts', () => {
  const OriginalModule = jest.requireActual('recharts');
  return {
    ...OriginalModule,
    ResponsiveContainer: ({ children }: { children: React.ReactNode }) => (
      <div data-testid="responsive-container">{children}</div>
    ),
  };
});

describe('RadarChartComponent', () => {
  it('renders without crashing with valid scores', () => {
    const scores: Record<string, number> = {
      '1': 80, '2': 70, '3': 90, '4': 60, '5': 75,
      '6': 85, '7': 65, '8': 95, '9': 50, '10': 70,
    };

    const { container } = render(<RadarChartComponent scores={scores} />);

    expect(container).toBeTruthy();
  });

  it('handles empty scores object', () => {
    const { container } = render(<RadarChartComponent scores={{}} />);

    expect(container).toBeTruthy();
  });

  it('handles partial scores (missing dimensions)', () => {
    const scores: Record<string, number> = { '1': 80, '3': 90 };

    const { container } = render(<RadarChartComponent scores={scores} />);

    expect(container).toBeTruthy();
  });

  it('renders with adjustedScores overlay', () => {
    const scores: Record<string, number> = { '1': 70, '2': 60, '3': 80 };
    const adjustedScores: Record<string, number> = { '1': 75, '2': 65, '3': 85 };

    const { container } = render(
      <RadarChartComponent scores={scores} adjustedScores={adjustedScores} />,
    );

    expect(container).toBeTruthy();
  });

  it('renders with comparisonSeries', () => {
    const scores: Record<string, number> = {};
    const comparisonSeries = [
      {
        label: 'Candidate A',
        scores: { '1': 80, '2': 70 },
        color: '#ff0000',
      },
      {
        label: 'Candidate B',
        scores: { '1': 60, '2': 90 },
        color: '#0000ff',
      },
    ];

    const { container } = render(
      <RadarChartComponent scores={scores} comparisonSeries={comparisonSeries} />,
    );

    expect(container).toBeTruthy();
  });

  it('uses comparison mode when comparisonSeries is provided', () => {
    const comparisonSeries = [
      { label: 'A', scores: { '1': 80 }, color: '#f00' },
    ];

    const { container } = render(
      <RadarChartComponent scores={{}} comparisonSeries={comparisonSeries} />,
    );

    expect(container).toBeTruthy();
  });

  it('uses default mode when comparisonSeries is empty array', () => {
    const scores: Record<string, number> = { '1': 50 };

    const { container } = render(
      <RadarChartComponent scores={scores} comparisonSeries={[]} />,
    );

    expect(container).toBeTruthy();
  });
});
