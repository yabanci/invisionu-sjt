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

function ProgressDots({ active }: { active: number }) {
  return (
    <div className="flex items-center gap-2">
      {[0, 1, 2].map((i) => (
        <div key={i} className={`w-2 h-2 rounded-full transition-all ${i <= active ? 'bg-brand-600 scale-110' : 'bg-gray-200'}`} />
      ))}
    </div>
  );
}

export default function CompletePage() {
  const t = useTranslations('complete');
  const searchParams = useSearchParams();
  const attemptId = searchParams?.get('attempt') ?? '';
  const { user } = useAuthStore();

  const [analysis, setAnalysis] = useState<Analysis | null>(null);
  const [polling, setPolling] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [pollingStage, setPollingStage] = useState(0);

  useEffect(() => {
    if (!attemptId) {
      setPolling(false);
      setError('No attempt ID found. Please take the test first.');
      return;
    }

    let cancelled = false;
    let intervalId: ReturnType<typeof setInterval>;
    let stageTimer: ReturnType<typeof setInterval>;

    // Cycle through processing stages for UX
    stageTimer = setInterval(() => {
      if (!cancelled) setPollingStage((s) => Math.min(s + 1, 2));
    }, 5000);

    async function poll() {
      try {
        const a = await getAnalysis(attemptId);
        if (cancelled) return;
        setAnalysis(a);
        if (a.status === 'done' || a.status === 'failed') {
          setPolling(false);
          clearInterval(intervalId);
          clearInterval(stageTimer);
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
      clearInterval(stageTimer);
    };
  }, [attemptId]);

  const isDone = analysis?.status === 'done';
  const isFailed = analysis?.status === 'failed';
  const isCommittee = user?.role === 'committee' || user?.role === 'admin';

  const pollingMessages = [
    'Scoring your SJT responses...',
    'Analyzing essay quality...',
    'Generating leadership insights...',
  ];

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col items-center justify-center px-4 sm:px-6">
      <div className="max-w-2xl w-full flex flex-col items-center gap-8">

        {/* Error state */}
        {error && (
          <div className="flex flex-col items-center gap-4 text-center">
            <div className="w-16 h-16 bg-red-50 rounded-full flex items-center justify-center">
              <svg className="w-8 h-8 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
              </svg>
            </div>
            <h1 className="text-2xl font-bold text-gray-900">Something went wrong</h1>
            <p className="text-gray-500">{error}</p>
            <Link
              href="/portal"
              className="px-6 py-3 rounded-xl bg-brand-800 font-semibold text-white text-sm hover:bg-brand-900 transition-colors"
            >
              Back to Portal
            </Link>
          </div>
        )}

        {/* Polling / scoring in progress */}
        {polling && !error && (
          <div className="flex flex-col items-center gap-6 text-center">
            <div className="relative">
              <div className="w-20 h-20 rounded-full border-4 border-brand-100" />
              <div className="absolute inset-0 w-20 h-20 rounded-full border-4 border-brand-600 border-t-transparent animate-spin" />
              <div className="absolute inset-0 flex items-center justify-center">
                <svg className="w-8 h-8 text-brand-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M9.813 15.904L9 18.75l-.813-2.846a4.5 4.5 0 00-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 003.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 003.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 00-3.09 3.09z" />
                </svg>
              </div>
            </div>
            <div>
              <h1 className="text-2xl font-bold text-gray-900 mb-2">{t('title')}</h1>
              <p className="text-gray-500 text-sm mb-4">{pollingMessages[pollingStage]}</p>
              <ProgressDots active={pollingStage} />
            </div>
            <p className="text-xs text-gray-400 max-w-sm">
              Our AI is analyzing your responses across 10 leadership dimensions. This usually takes 30-60 seconds.
            </p>
          </div>
        )}

        {/* Failed */}
        {isFailed && (
          <div className="flex flex-col items-center gap-4 text-center">
            <div className="w-16 h-16 bg-red-50 rounded-full flex items-center justify-center">
              <svg className="w-8 h-8 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
              </svg>
            </div>
            <h1 className="text-2xl font-bold text-gray-900">Scoring Failed</h1>
            <p className="text-gray-500 max-w-sm">
              There was an error analyzing your responses. The committee has been notified and will review your submission manually.
            </p>
            <Link href="/portal" className="text-brand-700 hover:text-brand-800 text-sm font-medium transition-colors">
              Back to Portal
            </Link>
          </div>
        )}

        {/* Done — show results */}
        {isDone && analysis && (
          <div className="w-full flex flex-col gap-6">
            <div className="text-center">
              <div className="w-16 h-16 bg-brand-50 rounded-full flex items-center justify-center mx-auto mb-4">
                <svg className="w-8 h-8 text-brand-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
                </svg>
              </div>
              <h1 className="text-2xl font-bold text-gray-900">{t('done')}</h1>
              <p className="text-gray-500 mt-2 text-sm">Your assessment has been scored successfully.</p>
            </div>

            {/* Consistency */}
            {analysis.consistency_score !== undefined && (
              <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
                <div className="flex items-center justify-between mb-3">
                  <div className="text-sm font-medium text-gray-500">Answer Consistency</div>
                  <div className="text-2xl font-bold text-gray-900">{analysis.consistency_score}%</div>
                </div>
                <div className="h-2.5 rounded-full bg-gray-100">
                  <div
                    className="h-2.5 rounded-full bg-brand-600 transition-all duration-1000"
                    style={{ width: `${analysis.consistency_score}%` }}
                  />
                </div>
              </div>
            )}

            {/* Dimension Scores */}
            {analysis.dimension_scores && (
              <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-3">
                <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-2">
                  Leadership Dimensions
                </h2>
                {Object.entries(analysis.dimension_scores).map(([dim, score]) => (
                  <div key={dim} className="flex items-center gap-3">
                    <span className="w-40 sm:w-48 text-sm text-gray-500 truncate">{DIM_NAMES[dim] ?? `Dim ${dim}`}</span>
                    <div className="flex-1 h-2.5 rounded-full bg-gray-100">
                      <div
                        className={`h-2.5 rounded-full transition-all duration-1000 ${score >= 75 ? 'bg-brand-500' : score >= 50 ? 'bg-amber-400' : 'bg-red-400'}`}
                        style={{ width: `${score}%` }}
                      />
                    </div>
                    <span className="w-8 text-sm font-mono text-gray-700 text-right">{score}</span>
                  </div>
                ))}
              </div>
            )}

            {/* Essay Scores */}
            {analysis.essay_scores && analysis.essay_scores.per_essay?.length > 0 && (
              <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Essay Score</h2>
                  <span className="text-2xl font-bold text-brand-700">{analysis.essay_scores.overall}/100</span>
                </div>
              </div>
            )}

            {/* What happens next */}
            <div className="bg-brand-50 rounded-2xl border border-brand-100 p-6">
              <h3 className="text-sm font-semibold text-brand-900 mb-2">What happens next?</h3>
              <ul className="text-sm text-brand-800 space-y-2">
                <li className="flex items-start gap-2">
                  <span className="text-brand-600 mt-0.5">1.</span>
                  The committee will review your full profile, including adjusted scores
                </li>
                <li className="flex items-start gap-2">
                  <span className="text-brand-600 mt-0.5">2.</span>
                  AI-generated interview questions are prepared based on your results
                </li>
                <li className="flex items-start gap-2">
                  <span className="text-brand-600 mt-0.5">3.</span>
                  You&#39;ll be contacted about next steps in the selection process
                </li>
              </ul>
            </div>

            {/* Navigation */}
            <div className="flex flex-col sm:flex-row gap-3 justify-center">
              <Link
                href="/portal"
                className="px-6 py-3 rounded-xl bg-white border border-gray-200 text-gray-700 text-sm font-medium hover:bg-gray-50 transition-colors text-center"
              >
                Back to Portal
              </Link>
              {isCommittee && (
                <Link
                  href="/dashboard"
                  className="px-6 py-3 rounded-xl bg-brand-800 text-white text-sm font-semibold hover:bg-brand-900 transition-colors text-center"
                >
                  Committee Dashboard
                </Link>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
