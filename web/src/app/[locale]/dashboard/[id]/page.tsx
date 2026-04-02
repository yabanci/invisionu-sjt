'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getCandidate } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import { RadarChartComponent } from '@/components/RadarChart';
import { FlagBadge } from '@/components/FlagBadge';
import type { CandidateProfile, FrictionBreakdown, EssayScoreResult } from '@/lib/api';

const DIM_NAMES = [
  'Challenge Injustice', 'Growth Mindset', 'Community Impact', 'Teamwork',
  'Initiative', 'Integrity', 'Resilience', 'Leadership w/o Status',
  'Interdisciplinary Thinking', 'Access & Equity',
];

function frictionColor(score: number): string {
  if (score > 0.6) return '#ef4444';
  if (score > 0.3) return '#f59e0b';
  return '#22c55e';
}

function schoolTypeLabel(t: string | undefined): string {
  switch (t) {
    case 'elite': return 'Elite (NIS / BIL / Private)';
    case 'rural': return 'Rural school';
    default: return 'Standard';
  }
}

function regionTypeLabel(r: string | undefined): string {
  switch (r) {
    case 'metro': return 'Metro (Almaty / Astana)';
    case 'city': return 'Regional city';
    case 'town': return 'Small town';
    case 'rural': return 'Rural area';
    default: return '—';
  }
}

function langLabel(l: string | undefined): string {
  switch (l) {
    case 'kazakh_only': return 'Kazakh only';
    case 'russian_only': return 'Russian only';
    case 'bilingual': return 'Bilingual';
    case 'trilingual': return 'Trilingual';
    default: return '—';
  }
}

function CandidateContextSection({
  profile,
  breakdown,
  rawScores,
  adjustedScores,
}: {
  profile: CandidateProfile;
  breakdown: FrictionBreakdown | undefined;
  rawScores: Record<string, number> | undefined;
  adjustedScores: Record<string, number> | undefined;
}) {
  const score = profile.friction_score;
  const color = score !== undefined ? frictionColor(score) : '#6b7280';

  return (
    <div className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-5">
      <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">
        Candidate Context
      </h2>

      {score === undefined ? (
        <p className="text-sm text-gray-500">Candidate has not completed their profile</p>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-x-8 gap-y-3 text-sm">
            <div>
              <div className="text-gray-500 mb-0.5">School Type</div>
              <div className="text-white">{schoolTypeLabel(profile.school_type)}</div>
            </div>
            <div>
              <div className="text-gray-500 mb-0.5">Region</div>
              <div className="text-white">{regionTypeLabel(profile.region_type)}</div>
            </div>
            <div>
              <div className="text-gray-500 mb-0.5">Home Language</div>
              <div className="text-white">{langLabel(profile.home_language)}</div>
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between text-sm mb-1.5">
              <span className="text-gray-400">Educational Friction</span>
              <span className="font-mono font-semibold" style={{ color }}>
                {score.toFixed(2)} / 1.0
              </span>
            </div>
            <div className="h-3 rounded-full bg-gray-800 overflow-hidden">
              <div
                className="h-full rounded-full transition-all"
                style={{ width: `${score * 100}%`, backgroundColor: color }}
              />
            </div>
          </div>

          {breakdown?.explanation && (
            <p className="text-sm text-gray-400 italic">"{breakdown.explanation}"</p>
          )}

          {rawScores && adjustedScores && (
            <div>
              <div className="text-sm text-gray-400 mb-3">Adjusted Scores</div>
              <RadarChartComponent scores={rawScores} adjustedScores={adjustedScores} />
              <div className="flex items-center gap-6 mt-3 text-xs text-gray-500">
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 border-t-2 border-dashed border-gray-500" />
                  Raw Score
                </span>
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 bg-indigo-500" />
                  Adjusted Score
                </span>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default function CandidateProfilePage() {
  const t = useTranslations('profile');
  const router = useRouter();
  const params = useParams();
  const candidateId = params?.id as string;
  const { user, _hasHydrated } = useAuthStore();

  const [profile, setProfile] = useState<CandidateProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [openRecs, setOpenRecs] = useState<Set<number>>(new Set());

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    getCandidate(candidateId)
      .then(setProfile)
      .catch(() => router.push('/dashboard'))
      .finally(() => setLoading(false));
  }, [_hasHydrated, user, candidateId, router]);

  function toggleRec(i: number) {
    setOpenRecs((prev) => {
      const next = new Set(prev);
      if (next.has(i)) next.delete(i);
      else next.add(i);
      return next;
    });
  }

  async function handleDownloadPDF() {
    window.open(`${process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1/candidates/${candidateId}/pdf`, '_blank');
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-gray-400">Loading...</div>
      </div>
    );
  }

  if (!profile) return null;

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      <header className="border-b border-gray-800">
        <div className="max-w-4xl mx-auto px-6 py-4 flex items-center gap-4">
          <Link href="/dashboard" className="text-gray-400 hover:text-white transition-colors">
            ← Back
          </Link>
          <span className="text-sm text-gray-600">|</span>
          <span className="text-xl font-bold text-indigo-400">inVision U</span>
        </div>
      </header>

      <div className="max-w-4xl mx-auto px-6 py-8 flex flex-col gap-8">
        {/* Header */}
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-2xl font-bold">{profile.name ?? t('title')}</h1>
            <p className="text-gray-400">{profile.email}</p>
          </div>
          <button
            onClick={handleDownloadPDF}
            className="px-4 py-2 rounded-lg bg-gray-800 border border-gray-700 text-sm text-gray-300 hover:bg-gray-700 transition-colors"
          >
            {t('downloadPdf')}
          </button>
        </div>

        {/* Consistency */}
        {profile.consistency_score !== undefined && (
          <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
            <div className="text-sm text-gray-400 mb-2">{t('consistency')}</div>
            <div className="flex items-center gap-4">
              <div className="text-4xl font-bold">{profile.consistency_score}%</div>
              <div className="flex-1 h-3 rounded-full bg-gray-800">
                <div
                  className="h-3 rounded-full bg-indigo-600"
                  style={{ width: `${profile.consistency_score}%` }}
                />
              </div>
            </div>
          </div>
        )}

        {/* Radar chart */}
        {profile.dimension_scores && (
          <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">{t('radar')}</h2>
            <RadarChartComponent scores={profile.dimension_scores} />
          </div>
        )}

        {/* Distance Traveled context */}
        <CandidateContextSection
          profile={profile}
          breakdown={profile.friction_breakdown}
          rawScores={profile.dimension_scores}
          adjustedScores={profile.adjusted_scores}
        />

        {/* Essay responses + scores + AI feedback */}
        {profile.essay_scores && profile.essay_scores.per_essay?.length > 0 && (
          <div className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Essays</h2>
              <span className="text-2xl font-bold text-emerald-400">{profile.essay_scores.overall}/100</span>
            </div>
            {profile.essay_scores.per_essay.map((es, i) => {
              const answer = profile.essay_answers?.find((a) => a.essay_question_id === es.essay_question_id);
              const question = profile.essay_questions?.find((q) => q.id === es.essay_question_id);
              return (
                <div key={i} className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-4">
                  {/* Question */}
                  {question && (
                    <div>
                      <div className="text-xs text-indigo-400 font-semibold uppercase tracking-wider mb-1">
                        Essay {i + 1}
                      </div>
                      <p className="text-sm text-gray-300">{question.body}</p>
                    </div>
                  )}

                  {/* Candidate response */}
                  {answer && (
                    <div className="rounded-lg bg-gray-800/50 border border-gray-700 p-4">
                      <div className="text-xs text-gray-500 uppercase tracking-wider mb-2">Candidate Response</div>
                      <p className="text-sm text-gray-200 whitespace-pre-wrap leading-relaxed">{answer.response}</p>
                    </div>
                  )}

                  {/* AI feedback */}
                  {es.feedback && (
                    <div className="rounded-lg bg-indigo-900/20 border border-indigo-800/40 p-4">
                      <div className="text-xs text-indigo-400 uppercase tracking-wider mb-2">AI Review</div>
                      <p className="text-sm text-gray-300 leading-relaxed">{es.feedback}</p>
                    </div>
                  )}

                  {/* Rubric scores */}
                  <div className="grid grid-cols-2 gap-x-6 gap-y-2 text-sm">
                    {[
                      { label: 'Critical Thinking', value: es.critical_thinking },
                      { label: 'Argumentation', value: es.argumentation },
                      { label: 'Self-Reflection', value: es.self_reflection },
                      { label: 'Specificity', value: es.specificity },
                    ].map((dim) => (
                      <div key={dim.label} className="flex items-center justify-between">
                        <span className="text-gray-400">{dim.label}</span>
                        <span className="font-mono text-white">{dim.value}</span>
                      </div>
                    ))}
                  </div>
                  <div className="pt-2 border-t border-gray-800 flex items-center justify-between text-sm">
                    <span className="text-gray-400">Overall</span>
                    <span className="font-mono font-semibold text-emerald-400">{es.score}/100</span>
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {/* Red flags */}
        {profile.red_flags && profile.red_flags.length > 0 && (
          <div className="flex flex-col gap-3">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">{t('redFlags')}</h2>
            {profile.red_flags.map((f, i) => (
              <div key={i}>
                <div className="text-xs text-gray-500 mb-1">{DIM_NAMES[f.dim - 1] ?? `Dim ${f.dim}`}</div>
                <FlagBadge severity={f.severity} note={f.note} />
              </div>
            ))}
          </div>
        )}

        {/* Interview recs */}
        {profile.interview_recs && profile.interview_recs.length > 0 && (
          <div className="flex flex-col gap-3">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">{t('interviewRecs')}</h2>
            {profile.interview_recs.map((rec, i) => (
              <div key={i} className="rounded-xl border border-gray-800 bg-gray-900 overflow-hidden">
                <button
                  className="w-full flex items-center justify-between px-5 py-4 text-left hover:bg-gray-800/50 transition-colors"
                  onClick={() => toggleRec(i)}
                >
                  <div>
                    <span className="text-xs text-indigo-400 mr-2">{DIM_NAMES[rec.dim - 1] ?? `Dim ${rec.dim}`}</span>
                    <span className="text-sm text-white">{rec.question}</span>
                  </div>
                  <span className="text-gray-500 text-sm">{openRecs.has(i) ? '▲' : '▼'}</span>
                </button>
                {openRecs.has(i) && (
                  <div className="px-5 pb-4 text-sm text-gray-400 border-t border-gray-800 pt-3">
                    {rec.why}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
