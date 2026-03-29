'use client';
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

interface Props {
  scores: Record<string, number>;
  adjustedScores?: Record<string, number>;
}

export function RadarChartComponent({ scores, adjustedScores }: Props) {
  const data = DIMENSION_NAMES.map((name, i) => ({
    subject: name,
    raw: scores[String(i + 1)] ?? 0,
    adjusted: adjustedScores ? (adjustedScores[String(i + 1)] ?? 0) : undefined,
    fullMark: 100,
  }));

  const values = Object.values(scores);
  const avg = values.length > 0 ? values.reduce((a, b) => a + b, 0) / values.length : 0;
  const rawColor = avg >= 75 ? '#22c55e' : avg >= 50 ? '#f59e0b' : '#ef4444';

  return (
    <ResponsiveContainer width="100%" height={400}>
      <RechartsRadarChart data={data} margin={{ top: 20, right: 30, bottom: 20, left: 30 }}>
        <PolarGrid stroke="#374151" />
        <PolarAngleAxis
          dataKey="subject"
          tick={{ fill: '#9ca3af', fontSize: 11 }}
        />
        {/* Raw scores — dashed when showing both */}
        <Radar
          name="Исходный скор"
          dataKey="raw"
          stroke={adjustedScores ? '#94a3b8' : rawColor}
          strokeDasharray={adjustedScores ? '4 4' : undefined}
          fill={adjustedScores ? 'none' : rawColor}
          fillOpacity={adjustedScores ? 0 : 0.25}
        />
        {/* Adjusted scores — solid blue overlay */}
        {adjustedScores && (
          <Radar
            name="Скорректированный скор"
            dataKey="adjusted"
            stroke="#2563eb"
            fill="#2563eb"
            fillOpacity={0.15}
          />
        )}
        {adjustedScores && <Legend wrapperStyle={{ fontSize: 12, color: '#9ca3af' }} />}
        <Tooltip
          contentStyle={{ backgroundColor: '#111827', border: '1px solid #374151', borderRadius: 8 }}
          labelStyle={{ color: '#e5e7eb' }}
          itemStyle={{ color: '#e5e7eb' }}
        />
      </RechartsRadarChart>
    </ResponsiveContainer>
  );
}
