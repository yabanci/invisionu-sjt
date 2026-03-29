'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getCandidates } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Candidate } from '@/lib/api';

function ScoreSquares({ scores }: { scores?: Record<string, number> }) {
  return (
    <div className="flex gap-1">
      {Array.from({ length: 10 }, (_, i) => {
        const score = scores?.[String(i + 1)];
        const color =
          score === undefined
            ? 'bg-gray-700'
            : score >= 75
              ? 'bg-green-500'
              : score >= 50
                ? 'bg-amber-500'
                : 'bg-red-500';
        return (
          <div
            key={i}
            title={`Dim ${i + 1}: ${score ?? 'N/A'}`}
            className={`w-4 h-4 rounded-sm ${color}`}
          />
        );
      })}
    </div>
  );
}

export default function DashboardPage() {
  const t = useTranslations('dashboard');
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) ?? 'ru';
  const { user, _hasHydrated } = useAuthStore();

  const [candidates, setCandidates] = useState<Candidate[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push(`/${locale}/login`);
      return;
    }
    if (user.role !== 'committee' && user.role !== 'admin') {
      router.push(`/${locale}`);
      return;
    }
    getCandidates()
      .then(setCandidates)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [_hasHydrated, user, locale, router]);

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-gray-400">Loading...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      <header className="border-b border-gray-800">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <Link href={`/${locale}`} className="text-xl font-bold text-indigo-400">
            inVision U
          </Link>
          <span className="text-sm text-gray-400">{t('title')}</span>
        </div>
      </header>

      <div className="max-w-6xl mx-auto px-6 py-8">
        <h1 className="text-2xl font-bold mb-6">{t('title')}</h1>

        {candidates.length === 0 ? (
          <div className="text-gray-400">{t('noData')}</div>
        ) : (
          <div className="overflow-x-auto rounded-xl border border-gray-800">
            <table className="w-full">
              <thead>
                <tr className="border-b border-gray-800 bg-gray-900">
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
                    {t('candidate')}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
                    Completed
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
                    {t('score')}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
                    Dimensions
                  </th>
                  <th className="px-6 py-3" />
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-800">
                {candidates.map((c) => (
                  <tr key={c.id} className="hover:bg-gray-900/50 transition-colors">
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-2">
                        {c.friction_score !== undefined && (
                          <span
                            title={`${c.region_type ?? ''} · ${c.school_type ?? ''} · барьер: ${c.friction_score.toFixed(2)}`}
                            className="flex-shrink-0 w-2.5 h-2.5 rounded-full"
                            style={{
                              backgroundColor:
                                c.friction_score > 0.6
                                  ? '#ef4444'
                                  : c.friction_score > 0.3
                                    ? '#f59e0b'
                                    : '#22c55e',
                            }}
                          />
                        )}
                        <div>
                          <div className="font-medium text-white">{c.name ?? '—'}</div>
                          <div className="text-xs text-gray-500">{c.email ?? c.id}</div>
                        </div>
                      </div>
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-400">
                      {c.completed_at ? new Date(c.completed_at).toLocaleDateString() : '—'}
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-300">
                      {c.consistency_score !== undefined ? `${c.consistency_score}%` : '—'}
                    </td>
                    <td className="px-6 py-4">
                      <ScoreSquares scores={c.dimension_scores} />
                    </td>
                    <td className="px-6 py-4 text-right">
                      <Link
                        href={`/${locale}/dashboard/${c.id}`}
                        className="text-sm text-indigo-400 hover:text-indigo-300 transition-colors"
                      >
                        {t('viewProfile')} →
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
