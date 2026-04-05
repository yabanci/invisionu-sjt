'use client';
import { useEffect, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { getCandidate } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import { Header } from '@/components/Header';
import { RadarChartComponent } from '@/components/RadarChart';
import type { CandidateProfile } from '@/lib/api';

const DIM_NAMES = [
  'Challenge Injustice', 'Growth Mindset', 'Community Impact', 'Teamwork',
  'Initiative', 'Integrity', 'Resilience', 'Leadership w/o Status',
  'Interdisciplinary Thinking', 'Access & Equity',
];

const COLORS = ['#16a34a', '#2563eb', '#d97706'];

function scoreColor(score: number): string {
  if (score >= 75) return 'text-green-700 bg-green-50';
  if (score >= 50) return 'text-amber-700 bg-amber-50';
  return 'text-red-700 bg-red-50';
}

export default function ComparePage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user, _hasHydrated } = useAuthStore();

  const ids = (searchParams?.get('ids') ?? '').split(',').filter(Boolean).slice(0, 3);
  const [profiles, setProfiles] = useState<CandidateProfile[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (ids.length < 2) {
      router.push('/dashboard');
      return;
    }
    Promise.all(ids.map((id) => getCandidate(id)))
      .then(setProfiles)
      .catch(() => router.push('/dashboard'))
      .finally(() => setLoading(false));
  }, [_hasHydrated, user, router, searchParams]);

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-12">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-48" />
            <div className="h-64 bg-gray-200 rounded-2xl" />
          </div>
        </div>
      </div>
    );
  }

  if (profiles.length < 2) return null;

  const comparisonSeries = profiles.map((p, i) => ({
    label: p.name ?? `Candidate ${i + 1}`,
    scores: p.dimension_scores ?? {},
    color: COLORS[i],
  }));

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="max-w-6xl mx-auto px-4 sm:px-6 py-6 sm:py-8 flex flex-col gap-6">
        <Link href="/dashboard" className="inline-flex items-center gap-1.5 text-sm text-gray-400 hover:text-gray-600 transition-colors w-fit">
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
          Back to Dashboard
        </Link>

        <h1 className="text-2xl font-bold text-gray-900">Candidate Comparison</h1>

        {/* Candidate headers */}
        <div className="grid gap-4" style={{ gridTemplateColumns: `repeat(${profiles.length}, minmax(0, 1fr))` }}>
          {profiles.map((p, i) => (
            <div key={p.id} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-5">
              <div className="flex items-center gap-3 mb-3">
                <div className="w-3 h-3 rounded-full shrink-0" style={{ backgroundColor: COLORS[i] }} />
                <div>
                  <div className="font-semibold text-gray-900 text-sm">{p.name ?? '—'}</div>
                  <div className="text-xs text-gray-400">{p.email}</div>
                </div>
              </div>
              <div className="flex items-center gap-4 text-sm">
                {p.friction_score !== undefined && (
                  <div>
                    <div className="text-xs text-gray-400">Friction</div>
                    <div className="font-mono font-semibold text-gray-700">{p.friction_score.toFixed(2)}</div>
                  </div>
                )}
                {p.consistency_score !== undefined && (
                  <div>
                    <div className="text-xs text-gray-400">Consistency</div>
                    <div className="font-mono font-semibold text-gray-700">{p.consistency_score}%</div>
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>

        {/* Radar chart overlay */}
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
          <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">Dimension Scores Overlay</h2>
          <RadarChartComponent
            scores={profiles[0].dimension_scores ?? {}}
            comparisonSeries={comparisonSeries}
          />
        </div>

        {/* Dimension scores table */}
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
          <div className="px-6 py-4 border-b border-gray-100">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Dimension Scores</h2>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-gray-100">
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Dimension</th>
                  {profiles.map((p, i) => (
                    <th key={p.id} className="px-4 py-3 text-center text-xs font-semibold uppercase tracking-wider" style={{ color: COLORS[i] }}>
                      {p.name ?? `#${i + 1}`}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {DIM_NAMES.map((dim, di) => (
                  <tr key={di} className="hover:bg-gray-50/50">
                    <td className="px-6 py-3 text-sm text-gray-700">{dim}</td>
                    {profiles.map((p) => {
                      const score = p.dimension_scores?.[String(di + 1)];
                      return (
                        <td key={p.id} className="px-4 py-3 text-center">
                          {score !== undefined ? (
                            <span className={`inline-block px-2.5 py-0.5 rounded-lg text-sm font-mono font-medium ${scoreColor(score)}`}>
                              {score}
                            </span>
                          ) : (
                            <span className="text-gray-300">—</span>
                          )}
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        {/* Summary row: essay + consistency */}
        <div className="grid gap-4" style={{ gridTemplateColumns: `repeat(${profiles.length}, minmax(0, 1fr))` }}>
          {profiles.map((p, i) => (
            <div key={p.id} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-5 flex flex-col gap-3">
              <div className="flex items-center gap-2 mb-1">
                <div className="w-2.5 h-2.5 rounded-full" style={{ backgroundColor: COLORS[i] }} />
                <span className="text-sm font-medium text-gray-700">{p.name ?? `Candidate ${i + 1}`}</span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-gray-400">Essay Score</span>
                <span className="font-mono font-semibold text-gray-900">
                  {p.essay_scores?.overall !== undefined ? `${p.essay_scores.overall}/100` : '—'}
                </span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-gray-400">Consistency</span>
                <span className="font-mono font-semibold text-gray-900">
                  {p.consistency_score !== undefined ? `${p.consistency_score}%` : '—'}
                </span>
              </div>
              <div className="flex items-center justify-between text-sm">
                <span className="text-gray-400">Friction Score</span>
                <span className="font-mono font-semibold text-gray-900">
                  {p.friction_score !== undefined ? p.friction_score.toFixed(2) : '—'}
                </span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
