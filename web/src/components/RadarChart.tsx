'use client';
import { useEffect, useState } from 'react';
import {
  RadarChart as RechartsRadarChart,
  PolarGrid,
  PolarAngleAxis,
  Radar,
  ResponsiveContainer,
  Tooltip,
  Legend,
} from 'recharts';

const DIMENSION_NAMES = [
  'Challenge Injustice',
  'Growth Mindset',
  'Community Impact',
  'Teamwork',
  'Initiative',
  'Integrity',
  'Resilience',
  'Leadership',
  'Interdisciplinary',
  'Access & Equity',
];

interface ComparisonSeries {
  label: string;
  scores: Record<string, number>;
  color: string;
}

interface Props {
  scores: Record<string, number>;
  adjustedScores?: Record<string, number>;
  comparisonSeries?: ComparisonSeries[];
}

function useIsDark() {
  const [isDark, setIsDark] = useState(false);
  useEffect(() => {
    const check = () => setIsDark(document.documentElement.classList.contains('dark'));
    check();
    const observer = new MutationObserver(check);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
    return () => observer.disconnect();
  }, []);
  return isDark;
}

export function RadarChartComponent({ scores, adjustedScores, comparisonSeries }: Props) {
  const isDark = useIsDark();

  const gridColor = isDark ? '#334155' : '#e5e7eb';
  const textColor = isDark ? '#94a3b8' : '#6b7280';
  const tooltipBg = isDark ? '#1e293b' : '#ffffff';
  const tooltipBorder = isDark ? '#334155' : '#e5e7eb';
  const tooltipLabel = isDark ? '#f1f5f9' : '#111827';
  const tooltipItem = isDark ? '#cbd5e1' : '#374151';

  // Comparison mode
  if (comparisonSeries && comparisonSeries.length > 0) {
    const data = DIMENSION_NAMES.map((name, i) => {
      const entry: Record<string, unknown> = { subject: name, fullMark: 100 };
      comparisonSeries.forEach((s, si) => {
        entry[`series_${si}`] = s.scores[String(i + 1)] ?? 0;
      });
      return entry;
    });

    return (
      <ResponsiveContainer width="100%" height={400}>
        <RechartsRadarChart data={data} margin={{ top: 20, right: 30, bottom: 20, left: 30 }}>
          <PolarGrid stroke={gridColor} />
          <PolarAngleAxis dataKey="subject" tick={{ fill: textColor, fontSize: 11 }} />
          {comparisonSeries.map((s, si) => (
            <Radar
              key={si}
              name={s.label}
              dataKey={`series_${si}`}
              stroke={s.color}
              fill={s.color}
              fillOpacity={0.08}
            />
          ))}
          <Legend wrapperStyle={{ fontSize: 12, color: textColor }} />
          <Tooltip
            contentStyle={{ backgroundColor: tooltipBg, border: `1px solid ${tooltipBorder}`, borderRadius: 12, boxShadow: '0 4px 6px -1px rgba(0,0,0,0.1)' }}
            labelStyle={{ color: tooltipLabel }}
            itemStyle={{ color: tooltipItem }}
          />
        </RechartsRadarChart>
      </ResponsiveContainer>
    );
  }

  // Default mode
  const data = DIMENSION_NAMES.map((name, i) => ({
    subject: name,
    raw: scores[String(i + 1)] ?? 0,
    adjusted: adjustedScores ? (adjustedScores[String(i + 1)] ?? 0) : undefined,
    fullMark: 100,
  }));

  const values = Object.values(scores);
  const avg = values.length > 0 ? values.reduce((a, b) => a + b, 0) / values.length : 0;
  const rawColor = avg >= 75 ? '#16a34a' : avg >= 50 ? '#d97706' : '#dc2626';

  return (
    <ResponsiveContainer width="100%" height={400}>
      <RechartsRadarChart data={data} margin={{ top: 20, right: 30, bottom: 20, left: 30 }}>
        <PolarGrid stroke={gridColor} />
        <PolarAngleAxis
          dataKey="subject"
          tick={{ fill: textColor, fontSize: 11 }}
        />
        <Radar
          name="Raw Score"
          dataKey="raw"
          stroke={adjustedScores ? '#9ca3af' : rawColor}
          strokeDasharray={adjustedScores ? '4 4' : undefined}
          fill={adjustedScores ? 'none' : rawColor}
          fillOpacity={adjustedScores ? 0 : 0.15}
        />
        {adjustedScores && (
          <Radar
            name="Adjusted Score"
            dataKey="adjusted"
            stroke="#16a34a"
            fill="#16a34a"
            fillOpacity={0.12}
          />
        )}
        {adjustedScores && <Legend wrapperStyle={{ fontSize: 12, color: textColor }} />}
        <Tooltip
          contentStyle={{ backgroundColor: tooltipBg, border: `1px solid ${tooltipBorder}`, borderRadius: 12, boxShadow: '0 4px 6px -1px rgba(0,0,0,0.1)' }}
          labelStyle={{ color: tooltipLabel }}
          itemStyle={{ color: tooltipItem }}
        />
      </RechartsRadarChart>
    </ResponsiveContainer>
  );
}
