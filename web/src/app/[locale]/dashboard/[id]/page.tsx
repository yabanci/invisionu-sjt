'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getCandidate, updateCandidateStatus, getPreferences, getBehavioralTags, getAttemptDetails, getQuestions } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import { Header } from '@/components/Header';
import { RadarChartComponent } from '@/components/RadarChart';
import { FlagBadge } from '@/components/FlagBadge';
import type { CandidateProfile, CandidateStatusType, FrictionBreakdown, EssayScoreResult, BehavioralTag, GrowthArea, Question } from '@/lib/api';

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

const STATUS_CONFIG: Record<CandidateStatusType, { label: string; bg: string; text: string; border: string }> = {
  pending: { label: 'Pending', bg: 'bg-gray-100', text: 'text-gray-700', border: 'border-gray-300' },
  shortlisted: { label: 'Shortlisted', bg: 'bg-green-50', text: 'text-green-700', border: 'border-green-300' },
  waitlisted: { label: 'Waitlisted', bg: 'bg-amber-50', text: 'text-amber-700', border: 'border-amber-300' },
  rejected: { label: 'Rejected', bg: 'bg-red-50', text: 'text-red-700', border: 'border-red-300' },
};

function ShortlistSection({
  candidateId,
  currentStatus,
  onStatusChange,
}: {
  candidateId: string;
  currentStatus: CandidateStatusType;
  onStatusChange: (status: CandidateStatusType) => void;
}) {
  const [note, setNote] = useState('');
  const [saving, setSaving] = useState(false);
  const cfg = STATUS_CONFIG[currentStatus];

  async function handleAction(status: CandidateStatusType) {
    setSaving(true);
    try {
      await updateCandidateStatus(candidateId, status, note);
      onStatusChange(status);
      setNote('');
    } finally {
      setSaving(false);
    }
  }

  const actions: { status: CandidateStatusType; label: string; className: string }[] = [
    { status: 'shortlisted', label: 'Shortlist', className: 'bg-green-600 text-white hover:bg-green-700' },
    { status: 'waitlisted', label: 'Waitlist', className: 'bg-amber-500 text-white hover:bg-amber-600' },
    { status: 'rejected', label: 'Reject', className: 'bg-red-600 text-white hover:bg-red-700' },
    { status: 'pending', label: 'Reset', className: 'bg-gray-200 text-gray-700 hover:bg-gray-300' },
  ];

  return (
    <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Decision</h2>
        <span className={`text-sm font-semibold px-3 py-1 rounded-full border ${cfg.bg} ${cfg.text} ${cfg.border}`}>
          {cfg.label}
        </span>
      </div>

      <textarea
        value={note}
        onChange={(e) => setNote(e.target.value)}
        placeholder="Add a note (optional)..."
        rows={2}
        className="w-full rounded-xl bg-gray-50 border border-gray-200 px-4 py-3 text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition resize-none"
      />

      <div className="flex flex-wrap gap-2">
        {actions.map((a) => (
          <button
            key={a.status}
            onClick={() => handleAction(a.status)}
            disabled={saving || currentStatus === a.status}
            className={`px-4 py-2 rounded-xl text-sm font-medium transition-colors disabled:opacity-40 disabled:cursor-not-allowed ${a.className}`}
          >
            {saving ? '...' : a.label}
          </button>
        ))}
      </div>
    </div>
  );
}

function CandidateContextSection({
  profile,
  breakdown,
  rawScores,
  adjustedScores,
  blindMode = false,
}: {
  profile: CandidateProfile;
  breakdown: FrictionBreakdown | undefined;
  rawScores: Record<string, number> | undefined;
  adjustedScores: Record<string, number> | undefined;
  blindMode?: boolean;
}) {
  const score = profile.friction_score;
  const color = score !== undefined ? frictionColor(score) : '#9ca3af';

  // In blind mode: hide ALL identifying context (school, region, language, friction)
  // Only show the adjusted radar chart (scores only, no biographical data)
  if (blindMode) {
    return rawScores && adjustedScores ? (
      <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-5">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">
          Score Adjustment (Distance Traveled)
        </h2>
        <p className="text-sm text-gray-500">
          Scores have been adjusted by the Distance Traveled algorithm to account for the candidate&#39;s educational context. Background details are hidden in blind review mode.
        </p>
        <RadarChartComponent scores={rawScores} adjustedScores={adjustedScores} />
        <div className="flex items-center gap-6 text-xs text-gray-400">
          <span className="flex items-center gap-1.5">
            <span className="inline-block w-6 h-0.5 border-t-2 border-dashed border-gray-400" />
            Raw Score
          </span>
          <span className="flex items-center gap-1.5">
            <span className="inline-block w-6 h-0.5 bg-brand-600" />
            Adjusted Score
          </span>
        </div>
      </div>
    ) : null;
  }

  return (
    <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-5">
      <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">
        Candidate Context
      </h2>

      {score === undefined ? (
        <p className="text-sm text-gray-400">Candidate has not completed their profile</p>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-x-8 gap-y-3 text-sm">
            <div>
              <div className="text-gray-400 mb-0.5">School Type</div>
              <div className="text-gray-900 font-medium">{schoolTypeLabel(profile.school_type)}</div>
            </div>
            <div>
              <div className="text-gray-400 mb-0.5">Region</div>
              <div className="text-gray-900 font-medium">{regionTypeLabel(profile.region_type)}</div>
            </div>
            <div>
              <div className="text-gray-400 mb-0.5">Home Language</div>
              <div className="text-gray-900 font-medium">{langLabel(profile.home_language)}</div>
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between text-sm mb-1.5">
              <span className="text-gray-500">Educational Friction</span>
              <span className="font-mono font-semibold" style={{ color }}>
                {score.toFixed(2)} / 1.0
              </span>
            </div>
            <div className="h-3 rounded-full bg-gray-100 overflow-hidden">
              <div
                className="h-full rounded-full transition-all"
                style={{ width: `${score * 100}%`, backgroundColor: color }}
              />
            </div>
          </div>

          {breakdown?.explanation && (
            <p className="text-sm text-gray-500 italic">&ldquo;{breakdown.explanation}&rdquo;</p>
          )}

          {rawScores && adjustedScores && (
            <div>
              <div className="text-sm text-gray-500 mb-3">Adjusted Scores</div>
              <RadarChartComponent scores={rawScores} adjustedScores={adjustedScores} />
              <div className="flex items-center gap-6 mt-3 text-xs text-gray-400">
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 border-t-2 border-dashed border-gray-400" />
                  Raw Score
                </span>
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 bg-brand-600" />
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
  const [candidateStatus, setCandidateStatus] = useState<CandidateStatusType>('pending');
  const [blindMode, setBlindMode] = useState(true);
  const [behavioralTags, setBehavioralTags] = useState<BehavioralTag[]>([]);
  const [behavioralPatterns, setBehavioralPatterns] = useState<Record<string, number>>({});
  const [testAnswers, setTestAnswers] = useState<{ id: string; question_id: string; rankings: Record<string, number>; answered_at: string }[]>([]);
  const [allQuestions, setAllQuestions] = useState<Question[]>([]);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    Promise.all([
      getCandidate(candidateId),
      getPreferences().catch(() => null),
      getBehavioralTags(candidateId).catch(() => null),
      getQuestions(1, 200).catch(() => null),
    ]).then(([p, prefs, behavioral, questionsData]) => {
      setProfile(p);
      setCandidateStatus(p.candidate_status ?? 'pending');
      if (prefs) {
        setBlindMode(prefs.blind_mode);
      }
      // If prefs is null (fetch failed), keep blind mode ON (fail-safe)
      if (behavioral) {
        setBehavioralTags(behavioral.tags);
        setBehavioralPatterns(behavioral.patterns);
      }
      if (questionsData) {
        setAllQuestions(questionsData.questions);
      }
      // Fetch attempt answers if candidate has an attempt
      if (p.attempt_id) {
        getAttemptDetails(p.attempt_id).then((details) => {
          setTestAnswers(details.answers ?? []);
        }).catch(() => {
          // attempt details not available
        });
      }
    }).catch(() => router.push('/dashboard')).finally(() => setLoading(false));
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
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-4xl mx-auto px-4 sm:px-6 py-12">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-48" />
            <div className="h-4 bg-gray-200 rounded w-64" />
            <div className="h-64 bg-gray-200 rounded-2xl mt-6" />
          </div>
        </div>
      </div>
    );
  }

  if (!profile) return null;

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="max-w-4xl mx-auto px-4 sm:px-6 py-6 sm:py-8 flex flex-col gap-6 sm:gap-8">
        {/* Back link + Header */}
        <Link href="/dashboard" className="inline-flex items-center gap-1.5 text-sm text-gray-400 hover:text-gray-600 transition-colors w-fit">
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
          Back to Dashboard
        </Link>

        <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">
              {blindMode ? 'Candidate Profile (Blind Mode)' : (profile.name ?? t('title'))}
            </h1>
            {!blindMode && <p className="text-gray-500 text-sm">{profile.email}</p>}
          </div>
          <div className="flex items-center gap-2">
            {blindMode && (
              <button
                onClick={() => setBlindMode(false)}
                className="px-4 py-2.5 rounded-xl bg-amber-50 border border-amber-200 text-sm text-amber-700 hover:bg-amber-100 transition-colors font-semibold shadow-sm"
              >
                Reveal Identity
              </button>
            )}
            <button
              onClick={handleDownloadPDF}
              className="px-4 py-2.5 rounded-xl bg-white border border-gray-200 text-sm text-gray-600 hover:bg-gray-50 transition-colors font-medium shadow-sm"
            >
              {t('downloadPdf')}
            </button>
          </div>
        </div>

        {/* Shortlist Actions */}
        <ShortlistSection
          candidateId={candidateId}
          currentStatus={candidateStatus}
          onStatusChange={setCandidateStatus}
        />

        {/* AI Recommendation */}
        {profile.dimension_scores && (() => {
          const scores = Object.values(profile.dimension_scores);
          const avg = scores.length > 0 ? scores.reduce((a, b) => a + b, 0) / scores.length : 0;
          const adjScores = profile.adjusted_scores ? Object.values(profile.adjusted_scores) : [];
          const adjAvg = adjScores.length > 0 ? adjScores.reduce((a, b) => a + b, 0) / adjScores.length : avg;
          const essayScore = profile.essay_scores?.overall ?? 0;
          const consistency = profile.consistency_score ?? 0;
          const friction = profile.friction_score ?? 0;

          // Composite score: weighted average
          const composite = Math.round(adjAvg * 0.45 + essayScore * 0.30 + consistency * 0.15 + (friction > 0.5 ? 10 : 0));
          const lowDims = scores.filter(s => s < 50).length;
          const highDims = scores.filter(s => s >= 75).length;

          let recommendation: 'strong_accept' | 'accept' | 'waitlist' | 'reject';
          let reasoning: string[] = [];

          if (composite >= 75 && lowDims === 0) {
            recommendation = 'strong_accept';
            reasoning.push(`Composite score ${composite}/100 — above threshold`);
            if (highDims >= 7) reasoning.push(`${highDims}/10 dimensions scored 75+`);
            if (essayScore >= 70) reasoning.push(`Strong essay performance (${essayScore}/100)`);
            if (friction > 0.5) reasoning.push(`High Distance Traveled (${friction.toFixed(2)}) — overcame significant barriers`);
          } else if (composite >= 60) {
            recommendation = 'accept';
            reasoning.push(`Composite score ${composite}/100 — meets standard`);
            if (adjAvg > avg + 5) reasoning.push(`Distance Traveled adjustment adds ${Math.round(adjAvg - avg)} points — context matters`);
            if (consistency >= 80) reasoning.push(`High answer consistency (${consistency}%)`);
          } else if (composite >= 45 || (friction > 0.6 && avg >= 40)) {
            recommendation = 'waitlist';
            reasoning.push(`Composite score ${composite}/100 — below standard but has potential`);
            if (friction > 0.6) reasoning.push(`High educational friction (${friction.toFixed(2)}) — consider contextual barriers`);
            if (lowDims > 0) reasoning.push(`${lowDims} dimension(s) need development`);
            if (essayScore >= 60 && avg < 55) reasoning.push(`Essay quality (${essayScore}) exceeds SJT — possible growth trajectory`);
          } else {
            recommendation = 'reject';
            reasoning.push(`Composite score ${composite}/100 — significantly below threshold`);
            if (lowDims >= 5) reasoning.push(`${lowDims} dimensions scored below 50`);
            if (consistency < 50) reasoning.push(`Low answer consistency (${consistency}%) — may indicate random responding`);
          }

          const recColors = {
            strong_accept: { bg: 'bg-emerald-50 border-emerald-200', icon: 'text-emerald-600', title: 'text-emerald-800', badge: 'bg-emerald-100 text-emerald-700' },
            accept: { bg: 'bg-brand-50 border-brand-200', icon: 'text-brand-600', title: 'text-brand-800', badge: 'bg-brand-100 text-brand-700' },
            waitlist: { bg: 'bg-amber-50 border-amber-200', icon: 'text-amber-600', title: 'text-amber-800', badge: 'bg-amber-100 text-amber-700' },
            reject: { bg: 'bg-red-50 border-red-200', icon: 'text-red-500', title: 'text-red-800', badge: 'bg-red-100 text-red-700' },
          };
          const recLabels = { strong_accept: 'Strong Accept', accept: 'Accept', waitlist: 'Waitlist', reject: 'Not Recommended' };
          const recIcons = {
            strong_accept: 'M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z',
            accept: 'M5 13l4 4L19 7',
            waitlist: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z',
            reject: 'M6 18L18 6M6 6l12 12',
          };
          const c = recColors[recommendation];

          return (
            <div className={`rounded-2xl border p-6 ${c.bg}`}>
              <div className="flex items-start gap-4">
                <div className={`w-12 h-12 rounded-xl flex items-center justify-center shrink-0 ${c.badge}`}>
                  <svg className="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                    <path strokeLinecap="round" strokeLinejoin="round" d={recIcons[recommendation]} />
                  </svg>
                </div>
                <div className="flex-1">
                  <div className="flex items-center gap-3 mb-2">
                    <h2 className={`text-lg font-bold ${c.title}`}>AI Recommendation: {recLabels[recommendation]}</h2>
                    <span className={`text-xs font-bold px-2.5 py-1 rounded-full ${c.badge}`}>Score: {composite}/100</span>
                  </div>
                  {/* Narrative AI Assessment */}
                  {(() => {
                    const dimEntries = Object.entries(profile.dimension_scores!);
                    const sortedByScore = [...dimEntries].sort(([, a], [, b]) => b - a);
                    const top3 = sortedByScore.slice(0, 3).map(([d, s]) => `${DIM_NAMES[Number(d) - 1]} (${s})`);
                    const bottom3 = sortedByScore.slice(-3).reverse().map(([d, s]) => `${DIM_NAMES[Number(d) - 1]} (${s})`);
                    const flagCount = profile.red_flags?.length ?? 0;

                    // In blind mode, don't reveal friction details — just mention adjustment exists
                    const frictionContext = blindMode
                      ? (adjAvg > avg + 3
                        ? `The Distance Traveled algorithm has applied a contextual adjustment, raising the effective dimension average from ${Math.round(avg)} to ${Math.round(adjAvg)}. This reflects educational barriers the candidate overcame.`
                        : `Minimal Distance Traveled adjustment applied. Raw and adjusted scores are similar.`)
                      : friction > 0.6
                        ? `This candidate comes from a disadvantaged educational background (friction score ${friction.toFixed(2)}/1.0), meaning their raw scores underestimate their true potential. After Distance Traveled adjustment, their effective average rises from ${Math.round(avg)} to ${Math.round(adjAvg)}.`
                        : friction > 0.3
                          ? `The candidate has a moderate educational disadvantage (friction ${friction.toFixed(2)}/1.0). Adjusted scores reflect a small contextual boost.`
                          : `The candidate comes from a relatively privileged educational background (friction ${friction.toFixed(2)}/1.0). Scores are minimally adjusted.`;

                    const essayContext = essayScore > 0
                      ? essayScore >= 75
                        ? `Their essays demonstrate strong critical thinking and self-reflection (${essayScore}/100), with specific examples and genuine introspection.`
                        : essayScore >= 50
                          ? `Essay responses are adequate (${essayScore}/100) but could show more depth and specificity.`
                          : `Essay quality is below expectations (${essayScore}/100) — responses are generic and lack concrete examples.`
                      : '';

                    const consistencyContext = consistency >= 80
                      ? `Answer consistency is high (${consistency}%), indicating deliberate, principled decision-making across scenarios.`
                      : consistency >= 50
                        ? `Answer consistency is moderate (${consistency}%), suggesting the candidate may interpret scenarios differently depending on context.`
                        : `Answer consistency is low (${consistency}%), which may indicate uncertain value priorities or difficulty with the assessment format.`;

                    return (
                      <div className="mt-4 text-sm text-gray-700 leading-relaxed space-y-3">
                        <p>
                          This candidate demonstrates strongest alignment with <strong>{top3[0]}</strong>, followed by {top3[1]} and {top3[2]}.
                          Areas requiring development include <strong>{bottom3[0]}</strong>, {bottom3[1]}, and {bottom3[2]}.
                        </p>
                        <p>{frictionContext}</p>
                        {essayContext && <p>{essayContext}</p>}
                        <p>{consistencyContext}</p>
                        {flagCount > 0 && (
                          <p className="text-amber-700 font-medium">
                            ⚠ {flagCount} area(s) flagged for committee review — see Red Flags section below for specific concerns and suggested interview questions.
                          </p>
                        )}
                      </div>
                    );
                  })()}

                  {/* Score breakdown */}
                  <div className="mt-4 pt-4 border-t border-gray-200/60">
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-sm">
                      <div className="bg-white/60 rounded-lg p-2.5 text-center">
                        <div className="text-xs text-gray-400 mb-0.5">Dimension Avg</div>
                        <div className="font-bold text-gray-800">{Math.round(adjAvg)}</div>
                      </div>
                      <div className="bg-white/60 rounded-lg p-2.5 text-center">
                        <div className="text-xs text-gray-400 mb-0.5">Essay Score</div>
                        <div className="font-bold text-gray-800">{essayScore || '—'}</div>
                      </div>
                      <div className="bg-white/60 rounded-lg p-2.5 text-center">
                        <div className="text-xs text-gray-400 mb-0.5">Consistency</div>
                        <div className="font-bold text-gray-800">{consistency}%</div>
                      </div>
                      <div className="bg-white/60 rounded-lg p-2.5 text-center">
                        <div className="text-xs text-gray-400 mb-0.5">Distance Bonus</div>
                        <div className="font-bold text-gray-800">{friction > 0.5 ? '+10' : '0'}</div>
                      </div>
                    </div>

                    {/* Dimension scores with full names */}
                    <div className="mt-3 flex flex-wrap gap-1.5">
                      {Object.entries(profile.dimension_scores!).map(([dim, score]) => {
                        const isAbove = score >= avg;
                        const name = DIM_NAMES[Number(dim) - 1] ?? `Dim ${dim}`;
                        return (
                          <span
                            key={dim}
                            className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium ${
                              isAbove ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-600'
                            }`}
                          >
                            {isAbove ? '↑' : '↓'} {name}: {score}
                          </span>
                        );
                      })}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          );
        })()}

        {/* Scoring Methodology — Transparency */}
        <details className="group">
          <summary className="cursor-pointer list-none flex items-center gap-2 bg-white rounded-2xl shadow-sm border border-gray-200 px-6 py-4 hover:bg-gray-50 transition-colors select-none">
            <svg className="w-4 h-4 text-gray-400 transition-transform group-open:rotate-90" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
            </svg>
            <span className="text-sm font-semibold text-gray-500 uppercase tracking-wider">How Scores Are Calculated</span>
            <span className="text-xs text-gray-400 ml-auto">Click to expand</span>
          </summary>
          <div className="bg-white rounded-b-2xl border border-t-0 border-gray-200 px-6 pb-6 pt-2 text-sm text-gray-600 space-y-4">
            <div>
              <h4 className="font-semibold text-gray-900 mb-1">SJT Dimension Scores (deterministic)</h4>
              <p>Each of the 100 scenarios has a validated answer key. The candidate&#39;s ranking is compared to the ideal ranking using: <code className="bg-gray-100 px-1.5 py-0.5 rounded text-xs">match = 3 - |candidate_rank - ideal_rank|</code> per option. Technique weights are applied: FC=1.2x, RS=1.3x, PB=1.1x, DT/TF=1.0x, FR=0.9x. No AI is involved — same answers always produce the same score.</p>
            </div>
            <div>
              <h4 className="font-semibold text-gray-900 mb-1">Consistency Score</h4>
              <p>Calculated from the standard deviation of per-question match scores. Low variance = high consistency (deliberate answering). High variance = possible random responding or inconsistent values.</p>
            </div>
            <div>
              <h4 className="font-semibold text-gray-900 mb-1">Distance Traveled Adjustment</h4>
              <p>Formula: <code className="bg-gray-100 px-1.5 py-0.5 rounded text-xs">adjusted = raw + friction × 15 × (1 - raw/100)</code>. Friction is computed from school quality (40%), geographic location (35%), and infrastructure access (25%). Maximum boost: 15 points. Weights based on PISA 2022 and Central Asia Program research.</p>
            </div>
            <div>
              <h4 className="font-semibold text-gray-900 mb-1">AI Composite Score</h4>
              <p>Formula: <code className="bg-gray-100 px-1.5 py-0.5 rounded text-xs">composite = adj_avg × 0.45 + essay × 0.30 + consistency × 0.15 + distance_bonus</code>. The distance bonus adds up to 10 points for candidates with friction &gt; 0.5.</p>
            </div>
            <div>
              <h4 className="font-semibold text-gray-900 mb-1">Essay Scoring (AI)</h4>
              <p>AI evaluates 4 rubrics: Critical Thinking (30%), Argumentation (25%), Self-Reflection (25%), Specificity (20%). Per-essay scores are averaged. AI quotes specific phrases from the response. 7 AI providers with automatic failover ensure reliability.</p>
            </div>
          </div>
        </details>

        {/* Consistency */}
        {profile.consistency_score !== undefined && (
          <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
            <div className="text-sm font-medium text-gray-500 mb-2">{t('consistency')}</div>
            <div className="flex items-center gap-4">
              <div className="text-4xl font-bold text-gray-900">{profile.consistency_score}%</div>
              <div className="flex-1 h-3 rounded-full bg-gray-100">
                <div
                  className="h-3 rounded-full bg-brand-600"
                  style={{ width: `${profile.consistency_score}%` }}
                />
              </div>
            </div>
          </div>
        )}

        {/* Radar chart */}
        {profile.dimension_scores && (
          <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">{t('radar')}</h2>
            <RadarChartComponent scores={profile.dimension_scores} />
          </div>
        )}

        {/* AI Reasoning — dimension explanations */}
        {profile.dimension_explanations && Object.keys(profile.dimension_explanations).length > 0 && (
          <details className="group">
            <summary className="cursor-pointer list-none flex items-center gap-2 text-sm font-semibold text-gray-400 uppercase tracking-wider select-none">
              <svg className="w-4 h-4 text-brand-500 transition-transform group-open:rotate-90" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
              </svg>
              Score Explanations
            </summary>
            <div className="mt-4 flex flex-col gap-3">
              {Object.entries(profile.dimension_explanations).map(([dim, explanation]) => (
                <div key={dim} className="bg-brand-50 border border-brand-100 rounded-xl p-4">
                  <div className="flex items-start gap-2.5">
                    <svg className="w-4 h-4 text-brand-500 mt-0.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                      <path strokeLinecap="round" strokeLinejoin="round" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                    <div>
                      <div className="text-sm font-semibold text-gray-800 mb-1">{dim}</div>
                      <p className="text-sm text-gray-600 leading-relaxed">{explanation}</p>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </details>
        )}

        {/* Distance Traveled context */}
        <CandidateContextSection
          profile={profile}
          breakdown={profile.friction_breakdown}
          rawScores={profile.dimension_scores}
          adjustedScores={profile.adjusted_scores}
          blindMode={blindMode}
        />

        {/* Behavioral Profile */}
        {(behavioralTags.length > 0 || Object.keys(behavioralPatterns).length > 0) && (
          <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-5">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Behavioral Profile</h2>

            {behavioralTags.length > 0 && (
              <div className="flex flex-wrap gap-2">
                {behavioralTags.map((tag) => (
                  <span
                    key={tag.tag}
                    title={tag.description}
                    className="inline-flex items-center px-3 py-1.5 rounded-full text-sm font-medium transition-colors"
                    style={{
                      backgroundColor: `rgba(79, 70, 229, ${0.1 + tag.strength * 0.3})`,
                      color: tag.strength > 0.5 ? '#312e81' : '#4338ca',
                    }}
                  >
                    {tag.tag}
                  </span>
                ))}
              </div>
            )}

            {Object.keys(behavioralPatterns).length > 0 && (
              <div className="flex flex-col gap-3">
                <div className="text-sm text-gray-500">Pattern Breakdown</div>
                {Object.entries(behavioralPatterns)
                  .sort(([, a], [, b]) => b - a)
                  .map(([name, value]) => (
                    <div key={name} className="flex items-center gap-3">
                      <div className="w-36 text-sm text-gray-600 capitalize shrink-0">
                        {name.replace(/_/g, ' ')}
                      </div>
                      <div className="flex-1 bg-gray-100 rounded-full h-2.5 overflow-hidden">
                        <div
                          className="h-full bg-indigo-500 rounded-full transition-all duration-500"
                          style={{ width: `${value * 100}%` }}
                        />
                      </div>
                      <div className="text-sm font-mono text-gray-500 w-10 text-right">
                        {(value * 100).toFixed(0)}%
                      </div>
                    </div>
                  ))}
              </div>
            )}
          </div>
        )}

        {/* Essay responses + scores + AI feedback */}
        {profile.essay_scores && profile.essay_scores.per_essay?.length > 0 && (
          <div className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Essays</h2>
              <span className="text-2xl font-bold text-brand-700">{profile.essay_scores.overall}/100</span>
            </div>
            {profile.essay_scores.per_essay.map((es, i) => {
              const answer = profile.essay_answers?.find((a) => a.essay_question_id === es.essay_question_id);
              const question = profile.essay_questions?.find((q) => q.id === es.essay_question_id);
              return (
                <div key={i} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 flex flex-col gap-4">
                  {question && (
                    <div>
                      <div className="text-xs text-brand-700 font-semibold uppercase tracking-wider mb-1">
                        Essay {i + 1}
                      </div>
                      <p className="text-sm text-gray-600">{question.body}</p>
                    </div>
                  )}

                  {answer && (
                    <div className="rounded-xl bg-gray-50 border border-gray-200 p-4">
                      <div className="text-xs text-gray-400 uppercase tracking-wider mb-2">Candidate Response</div>
                      <p className="text-sm text-gray-700 whitespace-pre-wrap leading-relaxed">{answer.response}</p>
                    </div>
                  )}

                  {es.feedback && (
                    <div className="rounded-xl bg-brand-50 border border-brand-200 p-4">
                      <div className="text-xs text-brand-700 uppercase tracking-wider mb-2">AI Review</div>
                      <p className="text-sm text-gray-700 leading-relaxed">{es.feedback}</p>
                    </div>
                  )}

                  <div className="grid grid-cols-2 gap-x-6 gap-y-2 text-sm">
                    {[
                      { label: 'Critical Thinking', value: es.critical_thinking },
                      { label: 'Argumentation', value: es.argumentation },
                      { label: 'Self-Reflection', value: es.self_reflection },
                      { label: 'Specificity', value: es.specificity },
                    ].map((dim) => (
                      <div key={dim.label} className="flex items-center justify-between">
                        <span className="text-gray-500">{dim.label}</span>
                        <span className="font-mono text-gray-900 font-medium">{dim.value}</span>
                      </div>
                    ))}
                  </div>
                  <div className="pt-2 border-t border-gray-200 flex items-center justify-between text-sm">
                    <span className="text-gray-500">Overall</span>
                    <span className="font-mono font-semibold text-brand-700">{es.score}/100</span>
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {/* Test Responses */}
        {testAnswers.length > 0 && allQuestions.length > 0 && (
          <details className="group">
            <summary className="cursor-pointer list-none flex items-center gap-2 text-sm font-semibold text-gray-400 uppercase tracking-wider select-none">
              <svg className="w-4 h-4 text-brand-500 transition-transform group-open:rotate-90" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
              </svg>
              Test Responses ({testAnswers.length} questions)
            </summary>
            <div className="mt-4 flex flex-col gap-3">
              {testAnswers.map((answer, idx) => {
                const question = allQuestions.find((q) => q.id === answer.question_id);
                if (!question) return null;
                const options = question.options ?? [];
                return (
                  <div key={answer.id} className="bg-white rounded-xl shadow-sm border border-gray-200 p-4">
                    <div className="text-xs text-brand-700 font-semibold mb-1">Q{idx + 1}</div>
                    <p className="text-sm text-gray-700 mb-2">{question.body}</p>
                    {question.context && (
                      <p className="text-xs text-gray-400 italic mb-2">{question.context}</p>
                    )}
                    <div className="flex flex-wrap gap-2">
                      {options.map((opt) => {
                        const rank = answer.rankings?.[opt.label];
                        const isIdeal = rank === 1;
                        const isWorst = rank === options.length;
                        const colorClass = isIdeal
                          ? 'bg-green-50 border-green-200 text-green-700'
                          : isWorst
                            ? 'bg-red-50 border-red-200 text-red-600'
                            : 'bg-gray-50 border-gray-200 text-gray-600';
                        return (
                          <span key={opt.label} className={`inline-flex items-center gap-1.5 text-xs px-2.5 py-1 rounded-lg border ${colorClass}`}>
                            <span className="font-bold">{opt.label}:</span>
                            <span className="font-mono">{rank !== undefined ? `#${rank}` : '—'}</span>
                          </span>
                        );
                      })}
                    </div>
                  </div>
                );
              })}
            </div>
          </details>
        )}

        {/* Growth Potential */}
        {(() => {
          const growthSignals: { dimension: string; explanation: string }[] = [];

          if (profile.growth_areas && profile.growth_areas.length > 0) {
            profile.growth_areas.forEach((area: GrowthArea) => {
              growthSignals.push({
                dimension: area.name,
                explanation: `${area.potential} potential — ${area.reasoning}`,
              });
            });
          } else if (profile.dimension_scores) {
            const dimScores = profile.dimension_scores;
            const adjScores = profile.adjusted_scores;
            const allScores = Object.values(dimScores);
            const avgScore = allScores.length > 0 ? allScores.reduce((a, b) => a + b, 0) / allScores.length : 0;

            // Signal 1: Distance Traveled boost — pick the dimension with the LARGEST absolute boost
            if (adjScores) {
              let bestDim = '';
              let bestBoost = 0;
              Object.keys(dimScores).forEach((dim) => {
                const raw = dimScores[dim];
                const adj = adjScores[dim];
                if (raw !== undefined && adj !== undefined && adj - raw > bestBoost) {
                  bestBoost = adj - raw;
                  bestDim = dim;
                }
              });
              if (bestBoost >= 5 && bestDim) {
                const raw = dimScores[bestDim];
                const adj = adjScores[bestDim];
                const name = DIM_NAMES[Number(bestDim) - 1] ?? `Dimension ${bestDim}`;
                growthSignals.push({
                  dimension: name,
                  explanation: `Distance Traveled adds +${bestBoost} points (${raw} → ${adj}). Educational context suggests this candidate's true ${name.toLowerCase()} ability is higher than raw scores indicate.`,
                });
              }
            }

            // Signal 2: Essay vs SJT gap — high self-awareness despite developing skills
            if (profile.essay_scores?.per_essay) {
              const avgReflection = profile.essay_scores.per_essay.reduce((s, e) => s + (e.self_reflection ?? 0), 0) / profile.essay_scores.per_essay.length;
              const essayOverall = profile.essay_scores.overall ?? 0;
              if (avgReflection >= 60 && essayOverall > avgScore + 10) {
                growthSignals.push({
                  dimension: 'Self-Awareness',
                  explanation: `Essay quality (${essayOverall}/100) exceeds SJT average (${Math.round(avgScore)}/100). Strong written reflection suggests higher leadership potential than situational tests alone capture.`,
                });
              }
            }

            // Signal 3: Strength-weakness contrast — shows growth potential when there's a wide gap
            const sortedDims = Object.entries(dimScores).sort(([, a], [, b]) => b - a);
            if (sortedDims.length >= 2) {
              const top = sortedDims[0];
              const bottom = sortedDims[sortedDims.length - 1];
              const topName = DIM_NAMES[Number(top[0]) - 1] ?? `Dimension ${top[0]}`;
              const bottomName = DIM_NAMES[Number(bottom[0]) - 1] ?? `Dimension ${bottom[0]}`;
              const gap = top[1] - bottom[1];
              if (gap >= 15 && top[1] >= 60) {
                growthSignals.push({
                  dimension: `${topName} → ${bottomName}`,
                  explanation: `Scores ${top[1]} in ${topName} but only ${bottom[1]} in ${bottomName} (${gap}-point gap). Candidates with one strong dimension often develop weaker areas faster when paired with targeted mentorship in ${bottomName.toLowerCase()}.`,
                });
              }
            }
          }

          if (growthSignals.length === 0) return null;

          const displayed = growthSignals.slice(0, 3);

          return (
            <div className="rounded-2xl border border-emerald-200 overflow-hidden">
              <div className="bg-gradient-to-r from-emerald-500 to-teal-500 px-6 py-4">
                <h2 className="text-sm font-semibold text-white uppercase tracking-wider">Growth Potential</h2>
              </div>
              <div className="bg-white p-6 flex flex-col gap-4">
                {displayed.map((signal, i) => (
                  <div key={i} className="flex items-start gap-3 bg-emerald-50 border border-emerald-100 rounded-xl p-4">
                    <svg className="w-5 h-5 text-emerald-500 mt-0.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                      <path strokeLinecap="round" strokeLinejoin="round" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
                    </svg>
                    <div>
                      <div className="text-sm font-semibold text-emerald-800 mb-0.5">
                        Growth potential: {signal.dimension}
                      </div>
                      <p className="text-sm text-gray-600 leading-relaxed">{signal.explanation}</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          );
        })()}

        {/* Red flags */}
        {profile.red_flags && profile.red_flags.length > 0 && (
          <div className="flex flex-col gap-3">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">{t('redFlags')}</h2>
            {profile.red_flags.map((f, i) => (
              <div key={i}>
                <div className="text-xs text-gray-400 mb-1">{DIM_NAMES[f.dim - 1] ?? `Dim ${f.dim}`}</div>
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
              <div key={i} className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
                <button
                  className="w-full flex items-center justify-between px-5 py-4 text-left hover:bg-gray-50 transition-colors"
                  onClick={() => toggleRec(i)}
                >
                  <div>
                    <span className="text-xs text-brand-700 font-medium mr-2">{DIM_NAMES[rec.dim - 1] ?? `Dim ${rec.dim}`}</span>
                    <span className="text-sm text-gray-900">{rec.question}</span>
                  </div>
                  <span className="text-gray-400 text-sm">{openRecs.has(i) ? '−' : '+'}</span>
                </button>
                {openRecs.has(i) && (
                  <div className="px-5 pb-4 text-sm text-gray-500 border-t border-gray-100 pt-3">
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
