'use client';
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { Header } from '@/components/Header';
import { getCandidates, getBehavioralTags } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Candidate, BehavioralTag } from '@/lib/api';

interface ReportCandidate extends Candidate {
  behavioral_tags?: BehavioralTag[];
}

export default function ReportPage() {
  const router = useRouter();
  const { user, _hasHydrated } = useAuthStore();
  const [candidates, setCandidates] = useState<ReportCandidate[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (user.role !== 'committee' && user.role !== 'admin') {
      router.push('/');
      return;
    }

    async function load() {
      try {
        const all = await getCandidates();
        const shortlisted = all.filter((c) => c.candidate_status === 'shortlisted');

        const withTags = await Promise.all(
          shortlisted.map(async (c) => {
            const behavioral = await getBehavioralTags(c.id).catch(() => null);
            return {
              ...c,
              behavioral_tags: behavioral?.tags ?? [],
            } as ReportCandidate;
          }),
        );

        setCandidates(withTags);
      } catch {
        // ignore
      } finally {
        setLoading(false);
      }
    }

    load();
  }, [_hasHydrated, user, router]);

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-4xl mx-auto px-4 sm:px-6 py-12">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-64" />
            <div className="h-64 bg-gray-200 rounded-2xl" />
          </div>
        </div>
      </div>
    );
  }

  const now = new Date().toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });

  return (
    <div className="min-h-screen bg-white">
      <div className="print:hidden">
        <Header />
      </div>

      <div className="max-w-4xl mx-auto px-4 sm:px-6 py-6 sm:py-8">
        <div className="print:hidden flex items-center justify-between mb-6">
          <Link
            href="/dashboard"
            className="inline-flex items-center gap-1.5 text-sm text-gray-400 hover:text-gray-600 transition-colors"
          >
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M15 19l-7-7 7-7" />
            </svg>
            Back to Dashboard
          </Link>
          <button
            onClick={() => window.print()}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
          >
            Print Report
          </button>
        </div>

        {/* Report header */}
        <div className="border-b-2 border-gray-900 pb-4 mb-8">
          <h1 className="text-3xl font-bold text-gray-900">inVision U &mdash; Committee Report</h1>
          <p className="text-sm text-gray-500 mt-1">Generated {now}</p>
          <p className="text-sm text-gray-500">
            {candidates.length} shortlisted candidate{candidates.length !== 1 ? 's' : ''}
          </p>
        </div>

        {candidates.length === 0 ? (
          <div className="text-center py-12 text-gray-400 text-sm">
            No shortlisted candidates to display.
          </div>
        ) : (
          <div className="space-y-8">
            {candidates.map((c, idx) => {
              const avgScore =
                c.dimension_scores && Object.keys(c.dimension_scores).length > 0
                  ? (
                      Object.values(c.dimension_scores).reduce((a, b) => a + b, 0) /
                      Object.values(c.dimension_scores).length
                    ).toFixed(1)
                  : null;

              return (
                <div
                  key={c.id}
                  className="border border-gray-200 rounded-xl p-6 break-inside-avoid"
                >
                  <div className="flex items-start justify-between mb-4">
                    <div>
                      <h2 className="text-lg font-bold text-gray-900">
                        {idx + 1}. {c.name ?? 'Unknown'}
                      </h2>
                      <p className="text-sm text-gray-500">{c.email}</p>
                    </div>
                    <span className="text-xs font-semibold px-3 py-1 rounded-full bg-green-50 text-green-700 border border-green-200">
                      Shortlisted
                    </span>
                  </div>

                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm mb-4">
                    <div>
                      <div className="text-gray-400 text-xs uppercase tracking-wider">Avg Score</div>
                      <div className="font-semibold text-gray-900">{avgScore ?? '--'}</div>
                    </div>
                    <div>
                      <div className="text-gray-400 text-xs uppercase tracking-wider">Consistency</div>
                      <div className="font-semibold text-gray-900">
                        {c.consistency_score !== undefined ? `${c.consistency_score}%` : '--'}
                      </div>
                    </div>
                    <div>
                      <div className="text-gray-400 text-xs uppercase tracking-wider">Friction</div>
                      <div className="font-semibold text-gray-900">
                        {c.friction_score !== undefined ? c.friction_score.toFixed(2) : '--'}
                      </div>
                    </div>
                    <div>
                      <div className="text-gray-400 text-xs uppercase tracking-wider">Status</div>
                      <div className="font-semibold text-green-700">Shortlisted</div>
                    </div>
                  </div>

                  {/* Dimension scores */}
                  {c.dimension_scores && Object.keys(c.dimension_scores).length > 0 && (
                    <div className="mb-4">
                      <div className="text-xs text-gray-400 uppercase tracking-wider mb-2">Dimension Scores</div>
                      <div className="flex gap-1">
                        {Array.from({ length: 10 }, (_, i) => {
                          const score = c.dimension_scores?.[String(i + 1)];
                          const color =
                            score === undefined
                              ? 'bg-gray-200'
                              : score >= 75
                                ? 'bg-green-500'
                                : score >= 50
                                  ? 'bg-amber-400'
                                  : 'bg-red-400';
                          return (
                            <div key={i} className="flex flex-col items-center gap-1">
                              <div className={`w-6 h-6 rounded ${color} flex items-center justify-center`}>
                                <span className="text-[10px] font-mono text-white">
                                  {score !== undefined ? Math.round(score) : '-'}
                                </span>
                              </div>
                              <span className="text-[10px] text-gray-400">{i + 1}</span>
                            </div>
                          );
                        })}
                      </div>
                    </div>
                  )}

                  {/* Behavioral tags */}
                  {c.behavioral_tags && c.behavioral_tags.length > 0 && (
                    <div>
                      <div className="text-xs text-gray-400 uppercase tracking-wider mb-2">Behavioral Tags</div>
                      <div className="flex flex-wrap gap-1.5">
                        {c.behavioral_tags.map((tag) => (
                          <span
                            key={tag.tag}
                            className="text-xs px-2 py-0.5 rounded-full font-medium"
                            style={{
                              backgroundColor: `rgba(79, 70, 229, ${0.1 + tag.strength * 0.3})`,
                              color: tag.strength > 0.5 ? '#312e81' : '#4338ca',
                            }}
                          >
                            {tag.tag}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
