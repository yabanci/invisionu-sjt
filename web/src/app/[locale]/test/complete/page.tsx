'use client';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getAnalysis } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Analysis } from '@/lib/api';

const DIM_NAMES: Record<string, string> = {
  '1': 'Challenge Injustice',
  '2': 'Growth Mindset',
  '3': 'Community Impact',
  '4': 'Teamwork',
  '5': 'Initiative',
  '6': 'Integrity',
  '7': 'Resilience',
  '8': 'Leadership w/o Status',
  '9': 'Interdisciplinary Thinking',
  '10': 'Access & Equity',
};

export default function CompletePage() {
  const t = useTranslations('complete');
  const searchParams = useSearchParams();
  const attemptId = searchParams?.get('attempt') ?? '';
  const { user } = useAuthStore();

  const [analysis, setAnalysis] = useState<Analysis | null>(null);
  const [polling, setPolling] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!attemptId) {
      setPolling(false);
      setError('No attempt ID found. Please take the test first.');
      return;
    }

    let cancelled = false;
    let intervalId: ReturnType<typeof setInterval>;

    async function poll() {
      try {
        const a = await getAnalysis(attemptId);
        if (cancelled) return;
        setAnalysis(a);
        if (a.status === 'done' || a.status === 'failed') {
          setPolling(false);
          clearInterval(intervalId);
        }
      } catch {
        // keep polling
      }
    }

    poll();
    intervalId = setInterval(poll, 3000);

    return () => {
      cancelled = true;
      clearInterval(intervalId);
    };
  }, [attemptId]);

  const isDone = analysis?.status === 'done';
  const isFailed = analysis?.status === 'failed';
  const isCommittee = user?.role === 'committee' || user?.role === 'admin';

  return (
    <div className="min-h-screen bg-gray-950 text-white flex flex-col items-center justify-center px-6">
      <div className="max-w-2xl w-full flex flex-col items-center gap-8">

        {/* Error state */}
        {error && (
          <div className="flex flex-col items-center gap-4">
            <h1 className="text-2xl font-bold text-red-400">Something went wrong</h1>
            <p className="text-gray-400 text-center">{error}</p>
            <Link
              href={"/test"}
              className="px-6 py-3 rounded-lg bg-indigo-600 font-semibold hover:bg-indigo-500 transition-colors"
            >
              Back to Test
            </Link>
          </div>
        )}

        {/* Polling / scoring in progress */}
        {polling && !error && (
          <div className="flex flex-col items-center gap-4">
            <div className="w-16 h-16 rounded-full border-4 border-indigo-600 border-t-transparent animate-spin" />
            <h1 className="text-2xl font-bold">{t('title')}</h1>
            <p className="text-gray-400 text-center">{t('subtitle')}</p>
          </div>
        )}

        {/* Failed */}
        {isFailed && (
          <div className="flex flex-col items-center gap-4">
            <h1 className="text-2xl font-bold text-red-400">Scoring Failed</h1>
            <p className="text-gray-400 text-center">
              There was an error scoring your test. The committee has been notified.
            </p>
          </div>
        )}

        {/* Done — show results */}
        {isDone && analysis && (
          <div className="w-full flex flex-col gap-6">
            <div className="text-center">
              <div className="text-5xl mb-3">🎉</div>
              <h1 className="text-2xl font-bold text-green-400">{t('done')}</h1>
              <p className="text-gray-400 mt-2">Your test has been scored successfully.</p>
            </div>

            {/* Consistency */}
            {analysis.consistency_score !== undefined && (
              <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
                <div className="text-sm text-gray-400 mb-2">Answer Consistency</div>
                <div className="flex items-center gap-4">
                  <div className="text-4xl font-bold text-white">{analysis.consistency_score}%</div>
                  <div className="flex-1 h-3 rounded-full bg-gray-800">
                    <div
                      className="h-3 rounded-full bg-indigo-600 transition-all"
                      style={{ width: `${analysis.consistency_score}%` }}
                    />
                  </div>
                </div>
              </div>
            )}

            {/* Dimension Scores */}
            {analysis.dimension_scores && (
              <div className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-3">
                <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-2">
                  Leadership Dimensions
                </h2>
                {Object.entries(analysis.dimension_scores).map(([dim, score]) => (
                  <div key={dim} className="flex items-center gap-3">
                    <span className="w-48 text-sm text-gray-400 truncate">{DIM_NAMES[dim] ?? `Dim ${dim}`}</span>
                    <div className="flex-1 h-2.5 rounded-full bg-gray-800">
                      <div
                        className={`h-2.5 rounded-full transition-all ${score >= 75 ? 'bg-green-500' : score >= 50 ? 'bg-amber-500' : 'bg-red-500'}`}
                        style={{ width: `${score}%` }}
                      />
                    </div>
                    <span className="w-8 text-sm font-mono text-gray-300 text-right">{score}</span>
                  </div>
                ))}
              </div>
            )}

            {/* Essay Scores */}
            {analysis.essay_scores && analysis.essay_scores.per_essay?.length > 0 && (
              <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
                <div className="flex items-center justify-between mb-3">
                  <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Essay Score</h2>
                  <span className="text-2xl font-bold text-emerald-400">{analysis.essay_scores.overall}/100</span>
                </div>
              </div>
            )}

            {/* Footer message */}
            <p className="text-center text-gray-500 text-sm">
              The committee will review your full profile, including adjusted scores and essay responses.
            </p>

            {/* Committee link */}
            {isCommittee && (
              <div className="text-center">
                <Link
                  href={"/dashboard"}
                  className="text-indigo-400 hover:text-indigo-300 text-sm transition-colors"
                >
                  Go to Committee Dashboard →
                </Link>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
