'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams, useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { getAnalysis } from '@/lib/api';
import type { Analysis } from '@/lib/api';

export default function CompletePage() {
  const t = useTranslations('complete');
  const router = useRouter();
  const params = useParams();
  const searchParams = useSearchParams();
  const locale = (params?.locale as string) ?? 'ru';
  const attemptId = searchParams?.get('attempt') ?? '';

  const [analysis, setAnalysis] = useState<Analysis | null>(null);
  const [polling, setPolling] = useState(true);

  useEffect(() => {
    if (!attemptId) return;

    const interval = setInterval(async () => {
      try {
        const a = await getAnalysis(attemptId);
        setAnalysis(a);
        if (a.status === 'done' || a.status === 'failed') {
          setPolling(false);
          clearInterval(interval);
        }
      } catch {
        // keep polling
      }
    }, 3000);

    // Trigger immediately
    getAnalysis(attemptId)
      .then((a) => {
        setAnalysis(a);
        if (a.status === 'done' || a.status === 'failed') {
          setPolling(false);
          clearInterval(interval);
        }
      })
      .catch(() => {});

    return () => clearInterval(interval);
  }, [attemptId]);

  const isDone = analysis?.status === 'done';

  return (
    <div className="min-h-screen bg-gray-950 text-white flex flex-col items-center justify-center px-6">
      <div className="max-w-2xl w-full flex flex-col items-center gap-8">
        {polling && (
          <div className="flex flex-col items-center gap-4">
            <div className="w-16 h-16 rounded-full border-4 border-indigo-600 border-t-transparent animate-spin" />
            <h1 className="text-2xl font-bold">{t('title')}</h1>
            <p className="text-gray-400 text-center">{t('subtitle')}</p>
          </div>
        )}

        {isDone && analysis && (
          <div className="w-full flex flex-col gap-6">
            <h1 className="text-2xl font-bold text-center text-green-400">{t('done')}</h1>

            {analysis.consistency_score !== undefined && (
              <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
                <div className="text-sm text-gray-400 mb-2">Consistency</div>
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

            {analysis.dimension_scores && (
              <div className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-3">
                <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-2">
                  Dimension Scores
                </h2>
                {Object.entries(analysis.dimension_scores).map(([dim, score]) => (
                  <div key={dim} className="flex items-center gap-3">
                    <span className="w-4 text-xs text-gray-500">{dim}</span>
                    <div className="flex-1 h-2 rounded-full bg-gray-800">
                      <div
                        className={`h-2 rounded-full transition-all ${score >= 75 ? 'bg-green-500' : score >= 50 ? 'bg-amber-500' : 'bg-red-500'}`}
                        style={{ width: `${score}%` }}
                      />
                    </div>
                    <span className="w-8 text-xs text-gray-400 text-right">{score}</span>
                  </div>
                ))}
              </div>
            )}

            <p className="text-center text-gray-400 text-sm">Полный профиль в панели комитета</p>
          </div>
        )}
      </div>
    </div>
  );
}
