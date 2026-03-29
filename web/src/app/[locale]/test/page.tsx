'use client';
import { useState, useEffect, useCallback, useRef } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { QuestionCard } from '@/components/QuestionCard';
import { getQuestions, createAttempt, submitAnswers, completeAttempt, getProfile, submitProfile } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Question } from '@/lib/api';

type Rankings = Record<string, Record<string, number>>;

function ProfileStep({
  locale,
  onComplete,
}: {
  locale: string;
  onComplete: () => void;
}) {
  const t = useTranslations('profileStep');
  const [schoolName, setSchoolName] = useState('');
  const [city, setCity] = useState('');
  const [homeLanguage, setHomeLanguage] = useState('');
  const [saving, setSaving] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!schoolName.trim() || !city.trim() || !homeLanguage) return;
    setSaving(true);
    try {
      await submitProfile({ school_name: schoolName, city, home_language: homeLanguage });
      onComplete();
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="min-h-screen bg-gray-950 text-white flex items-center justify-center">
      <div className="w-full max-w-md px-6">
        <div className="mb-8">
          <div className="text-xs font-semibold text-indigo-400 uppercase tracking-wider mb-2">
            inVision U
          </div>
          <h1 className="text-2xl font-bold">{t('title')}</h1>
        </div>

        <form onSubmit={handleSubmit} className="flex flex-col gap-5">
          <div>
            <label className="block text-sm text-gray-400 mb-1.5">{t('school_label')}</label>
            <input
              className="w-full rounded-lg bg-gray-900 border border-gray-700 px-4 py-3 text-white placeholder-gray-600 focus:outline-none focus:border-indigo-500"
              placeholder={t('school_placeholder')}
              value={schoolName}
              onChange={(e) => setSchoolName(e.target.value)}
              required
            />
          </div>

          <div>
            <label className="block text-sm text-gray-400 mb-1.5">{t('city_label')}</label>
            <input
              className="w-full rounded-lg bg-gray-900 border border-gray-700 px-4 py-3 text-white placeholder-gray-600 focus:outline-none focus:border-indigo-500"
              placeholder={t('city_placeholder')}
              value={city}
              onChange={(e) => setCity(e.target.value)}
              required
            />
          </div>

          <div>
            <label className="block text-sm text-gray-400 mb-1.5">{t('language_label')}</label>
            <select
              className="w-full rounded-lg bg-gray-900 border border-gray-700 px-4 py-3 text-white focus:outline-none focus:border-indigo-500"
              value={homeLanguage}
              onChange={(e) => setHomeLanguage(e.target.value)}
              required
            >
              <option value="" disabled>—</option>
              <option value="kazakh_only">{t('language_kazakh')}</option>
              <option value="russian_only">{t('language_russian')}</option>
              <option value="bilingual">{t('language_bilingual')}</option>
              <option value="trilingual">{t('language_trilingual')}</option>
            </select>
          </div>

          <button
            type="submit"
            disabled={saving || !schoolName.trim() || !city.trim() || !homeLanguage}
            className="mt-2 px-6 py-3 rounded-lg bg-indigo-600 font-semibold hover:bg-indigo-500 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
          >
            {saving ? '...' : t('submit')}
          </button>
        </form>
      </div>
    </div>
  );
}

export default function TestPage() {
  const t = useTranslations('test');
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) ?? 'ru';
  const { user, _hasHydrated } = useAuthStore();

  const [profileCompleted, setProfileCompleted] = useState<boolean | null>(null);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [attemptId, setAttemptId] = useState<string | null>(null);
  const [currentIndex, setCurrentIndex] = useState(0);
  const [rankings, setRankings] = useState<Rankings>({});
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const lastSavedRef = useRef(0);

  useEffect(() => {
    // Wait for Zustand to hydrate from sessionStorage before checking auth.
    // Without this, user is null on first render even when logged in.
    if (!_hasHydrated) return;
    if (!user) {
      router.push(`/${locale}/login`);
      return;
    }
    async function init() {
      try {
        const [profileRes, qRes, attempt] = await Promise.all([
          getProfile(),
          getQuestions(1, 100),
          createAttempt(locale),
        ]);
        setProfileCompleted(profileRes.profile_completed);
        setQuestions(qRes.questions);
        setAttemptId(attempt.id);
      } catch (err) {
        console.error('[test] init failed:', err);
        router.push(`/${locale}/login`);
      } finally {
        setLoading(false);
      }
    }
    init();
  }, [_hasHydrated, user, locale, router]);

  const handleRankChange = useCallback((label: string, rank: number) => {
    const qId = questions[currentIndex]?.id;
    if (!qId) return;
    setRankings((prev) => ({
      ...prev,
      [qId]: { ...(prev[qId] ?? {}), [label]: rank },
    }));
  }, [questions, currentIndex]);

  const currentQuestion = questions[currentIndex];
  const currentRankings = currentQuestion ? (rankings[currentQuestion.id] ?? {}) : {};

  const allRanked = currentQuestion
    ? currentQuestion.options.every((o) => currentRankings[o.label] !== undefined) &&
      new Set(Object.values(currentRankings)).size === currentQuestion.options.length
    : false;

  async function autoSave(upToIndex: number) {
    if (!attemptId) return;
    const answers = questions
      .slice(lastSavedRef.current, upToIndex)
      .filter((q) => rankings[q.id])
      .map((q) => ({ question_id: q.id, rankings: rankings[q.id] }));
    if (answers.length === 0) return;
    setSaving(true);
    try {
      await submitAnswers(attemptId, answers);
      lastSavedRef.current = upToIndex;
    } finally {
      setSaving(false);
    }
  }

  async function handleNext() {
    if (!allRanked) return;
    const nextIndex = currentIndex + 1;

    // Auto-save every 5 questions
    if (nextIndex % 5 === 0 || nextIndex >= questions.length) {
      await autoSave(nextIndex);
    }

    if (nextIndex >= questions.length) {
      // Save remaining + complete
      if (attemptId) {
        const remaining = questions
          .slice(lastSavedRef.current)
          .filter((q) => rankings[q.id])
          .map((q) => ({ question_id: q.id, rankings: rankings[q.id] }));
        if (remaining.length > 0) {
          await submitAnswers(attemptId, remaining);
        }
        await completeAttempt(attemptId);
        router.push(`/${locale}/test/complete?attempt=${attemptId}`);
      }
      return;
    }

    setCurrentIndex(nextIndex);
  }

  function handlePrev() {
    if (currentIndex > 0) setCurrentIndex(currentIndex - 1);
  }

  const isLast = currentIndex === questions.length - 1;
  const progress = questions.length > 0 ? ((currentIndex + 1) / questions.length) * 100 : 0;

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-gray-400">Loading...</div>
      </div>
    );
  }

  if (profileCompleted === false) {
    return <ProfileStep locale={locale} onComplete={() => setProfileCompleted(true)} />;
  }

  if (!currentQuestion) return null;

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      {/* Progress bar */}
      <div className="fixed top-0 left-0 right-0 z-10 bg-gray-900 border-b border-gray-800">
        <div className="h-1 bg-indigo-600 transition-all duration-300" style={{ width: `${progress}%` }} />
        <div className="max-w-3xl mx-auto px-6 py-3 flex items-center justify-between text-sm text-gray-400">
          <span>
            {t('question')} {currentIndex + 1}/{questions.length} · {t('dimension')} {currentQuestion.dimension}
          </span>
          <span className="text-xs">
            {saving ? t('saving') : ''}
          </span>
        </div>
      </div>

      <div className="max-w-3xl mx-auto px-6 pt-20 pb-32">
        <QuestionCard
          question={currentQuestion}
          locale={locale}
          rankings={currentRankings}
          onChange={handleRankChange}
          total={questions.length}
        />
      </div>

      {/* Nav buttons */}
      <div className="fixed bottom-0 left-0 right-0 bg-gray-900 border-t border-gray-800">
        <div className="max-w-3xl mx-auto px-6 py-4 flex items-center justify-between">
          <button
            onClick={handlePrev}
            disabled={currentIndex === 0}
            className="px-5 py-2.5 rounded-lg bg-gray-800 text-gray-300 hover:bg-gray-700 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
          >
            {t('prev')}
          </button>
          <button
            onClick={handleNext}
            disabled={!allRanked}
            className="px-6 py-2.5 rounded-lg bg-indigo-600 font-semibold hover:bg-indigo-500 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
          >
            {isLast ? t('submit') : t('next')}
          </button>
        </div>
      </div>
    </div>
  );
}
