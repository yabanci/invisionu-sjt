'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getCandidate } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import { RadarChartComponent } from '@/components/RadarChart';
import { FlagBadge } from '@/components/FlagBadge';
import type { CandidateProfile, FrictionBreakdown } from '@/lib/api';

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
    case 'elite': return 'Элитная / NIS / BIL';
    case 'rural': return 'Сельская школа';
    default: return 'Стандартная';
  }
}

function regionTypeLabel(r: string | undefined): string {
  switch (r) {
    case 'metro': return 'Мегаполис (Алматы / Астана)';
    case 'city': return 'Областной центр';
    case 'town': return 'Малый город / посёлок';
    case 'rural': return 'Сельская местность';
    default: return '—';
  }
}

function langLabel(l: string | undefined): string {
  switch (l) {
    case 'kazakh_only': return 'Только казахский';
    case 'russian_only': return 'Только русский';
    case 'bilingual': return 'Казахский + Русский';
    case 'trilingual': return 'Казахский + Русский + Английский';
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
        Контекст кандидата
      </h2>

      {score === undefined ? (
        <p className="text-sm text-gray-500">Кандидат не заполнил профиль</p>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-x-8 gap-y-3 text-sm">
            <div>
              <div className="text-gray-500 mb-0.5">Тип школы</div>
              <div className="text-white">{schoolTypeLabel(profile.school_type)}</div>
            </div>
            <div>
              <div className="text-gray-500 mb-0.5">Регион</div>
              <div className="text-white">{regionTypeLabel(profile.region_type)}</div>
            </div>
            <div>
              <div className="text-gray-500 mb-0.5">Язык дома</div>
              <div className="text-white">{langLabel(profile.home_language)}</div>
            </div>
          </div>

          <div>
            <div className="flex items-center justify-between text-sm mb-1.5">
              <span className="text-gray-400">Образовательный барьер</span>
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
              <div className="text-sm text-gray-400 mb-3">Скорректированные оценки</div>
              <RadarChartComponent scores={rawScores} adjustedScores={adjustedScores} />
              <div className="flex items-center gap-6 mt-3 text-xs text-gray-500">
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 border-t-2 border-dashed border-gray-500" />
                  Исходный скор
                </span>
                <span className="flex items-center gap-1.5">
                  <span className="inline-block w-6 h-0.5 bg-indigo-500" />
                  Скорректированный скор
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
  const locale = (params?.locale as string) ?? 'ru';
  const candidateId = params?.id as string;
  const { user, _hasHydrated } = useAuthStore();

  const [profile, setProfile] = useState<CandidateProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [openRecs, setOpenRecs] = useState<Set<number>>(new Set());

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push(`/${locale}/login`);
      return;
    }
    getCandidate(candidateId)
      .then(setProfile)
      .catch(() => router.push(`/${locale}/dashboard`))
      .finally(() => setLoading(false));
  }, [_hasHydrated, user, candidateId, locale, router]);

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
          <Link href={`/${locale}/dashboard`} className="text-gray-400 hover:text-white transition-colors">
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
