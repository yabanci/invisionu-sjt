'use client';
import { useState, useEffect, useCallback, useRef } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { QuestionCard } from '@/components/QuestionCard';
import { EssayCard } from '@/components/EssayCard';
import { getQuestions, createAttempt, submitAnswers, completeAttempt, getProfile, submitProfile, getEssayQuestions, submitEssays, saveProctoring } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Question, EssayQuestion } from '@/lib/api';

type Rankings = Record<string, Record<string, number>>;

/* ── Profile Step ── */
function ProfileStep({ onComplete }: { onComplete: () => void }) {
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
    <div className="min-h-screen bg-gray-50 flex items-center justify-center px-4">
      <div className="w-full max-w-lg">
        <div className="mb-8">
          <Link href="/portal" className="inline-flex items-center gap-1.5 text-sm text-gray-400 hover:text-gray-600 transition-colors mb-6">
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M15 19l-7-7 7-7" />
            </svg>
            Back to Portal
          </Link>
          <div className="flex items-center gap-2 mb-1">
            <span className="text-xs font-semibold text-brand-700 bg-brand-50 border border-brand-200 px-2.5 py-0.5 rounded-full">Step 1 of 3</span>
          </div>
          <h1 className="text-2xl font-bold text-gray-900 mt-3">{t('title')}</h1>
          <p className="text-gray-500 text-sm mt-1">This helps us understand your educational context and apply fair scoring adjustments.</p>
        </div>

        <form onSubmit={handleSubmit} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 sm:p-8 flex flex-col gap-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">{t('school_label')}</label>
            <input
              className="w-full rounded-xl bg-gray-50 border border-gray-200 px-4 py-3 text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition"
              placeholder={t('school_placeholder')}
              value={schoolName}
              onChange={(e) => setSchoolName(e.target.value)}
              required
            />
            <p className="text-xs text-gray-400 mt-1.5">We use this to determine school type classification</p>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">{t('city_label')}</label>
            <input
              className="w-full rounded-xl bg-gray-50 border border-gray-200 px-4 py-3 text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition"
              placeholder={t('city_placeholder')}
              value={city}
              onChange={(e) => setCity(e.target.value)}
              required
            />
            <p className="text-xs text-gray-400 mt-1.5">Helps us determine your region classification</p>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">{t('language_label')}</label>
            <select
              className="w-full rounded-xl bg-gray-50 border border-gray-200 px-4 py-3 text-sm text-gray-900 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition"
              value={homeLanguage}
              onChange={(e) => setHomeLanguage(e.target.value)}
              required
            >
              <option value="" disabled>Select your primary language</option>
              <option value="kazakh_only">{t('language_kazakh')}</option>
              <option value="russian_only">{t('language_russian')}</option>
              <option value="bilingual">{t('language_bilingual')}</option>
              <option value="trilingual">{t('language_trilingual')}</option>
            </select>
          </div>

          <div className="bg-brand-50 rounded-xl border border-brand-100 p-4 flex gap-3">
            <svg className="w-5 h-5 text-brand-600 shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <p className="text-xs text-brand-800 leading-relaxed">
              This information is used solely for the Distance Traveled algorithm, which ensures candidates from
              disadvantaged backgrounds are evaluated fairly. It does not affect your raw test scores.
            </p>
          </div>

          <button
            type="submit"
            disabled={saving || !schoolName.trim() || !city.trim() || !homeLanguage}
            className="mt-2 px-6 py-3.5 rounded-xl bg-brand-800 font-semibold text-white text-sm hover:bg-brand-900 disabled:opacity-40 disabled:cursor-not-allowed transition-colors flex items-center justify-center gap-2"
          >
            {saving && <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />}
            {saving ? 'Saving...' : t('submit')}
          </button>
        </form>
      </div>
    </div>
  );
}

/* ── Welcome Screen ── */
function WelcomeScreen({ onStart, questionCount }: { onStart: () => void; questionCount: number }) {
  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center px-4">
      <div className="max-w-lg w-full">
        <Link href="/portal" className="inline-flex items-center gap-1.5 text-sm text-gray-400 hover:text-gray-600 transition-colors mb-8">
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
          Back to Portal
        </Link>

        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 sm:p-8">
          <div className="w-14 h-14 rounded-2xl bg-brand-100 text-brand-700 flex items-center justify-center mb-6">
            <svg className="w-7 h-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 002.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 00-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 00.75-.75 2.25 2.25 0 00-.1-.664m-5.8 0A2.251 2.251 0 0113.5 2.25H15a2.25 2.25 0 012.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25zM6.75 12h.008v.008H6.75V12zm0 3h.008v.008H6.75V15zm0 3h.008v.008H6.75V18z" />
            </svg>
          </div>

          <h1 className="text-2xl font-bold text-gray-900 mb-2">Situational Judgment Test</h1>
          <p className="text-gray-500 text-sm leading-relaxed mb-6">
            You&#39;ll be presented with {questionCount} realistic leadership scenarios. For each scenario,
            rank 4 possible responses from most effective (1) to least effective (4).
          </p>

          <div className="space-y-3 mb-8">
            <div className="flex items-start gap-3 text-sm">
              <div className="w-6 h-6 rounded-full bg-brand-50 text-brand-600 flex items-center justify-center shrink-0 text-xs font-bold mt-0.5">1</div>
              <div>
                <span className="font-medium text-gray-900">Read the scenario carefully</span>
                <span className="text-gray-500"> — understand the situation before responding</span>
              </div>
            </div>
            <div className="flex items-start gap-3 text-sm">
              <div className="w-6 h-6 rounded-full bg-brand-50 text-brand-600 flex items-center justify-center shrink-0 text-xs font-bold mt-0.5">2</div>
              <div>
                <span className="font-medium text-gray-900">Rank all 4 options</span>
                <span className="text-gray-500"> — each rank (1-4) must be used exactly once</span>
              </div>
            </div>
            <div className="flex items-start gap-3 text-sm">
              <div className="w-6 h-6 rounded-full bg-brand-50 text-brand-600 flex items-center justify-center shrink-0 text-xs font-bold mt-0.5">3</div>
              <div>
                <span className="font-medium text-gray-900">Be honest</span>
                <span className="text-gray-500"> — there are no &quot;trick&quot; questions; rank by what you believe is most effective</span>
              </div>
            </div>
          </div>

          <div className="flex flex-col sm:flex-row gap-3 sm:items-center justify-between p-4 rounded-xl bg-gray-50 border border-gray-100 mb-6">
            <div className="flex items-center gap-4 text-sm">
              <div>
                <span className="text-gray-400">Questions</span>
                <div className="font-semibold text-gray-900">{questionCount}</div>
              </div>
              <div className="w-px h-8 bg-gray-200" />
              <div>
                <span className="text-gray-400">Est. Time</span>
                <div className="font-semibold text-gray-900">~35 min</div>
              </div>
              <div className="w-px h-8 bg-gray-200" />
              <div>
                <span className="text-gray-400">Auto-save</span>
                <div className="font-semibold text-brand-600">Every 5 questions</div>
              </div>
            </div>
          </div>

          <button
            onClick={onStart}
            className="w-full rounded-xl bg-brand-800 py-3.5 font-semibold text-white text-sm hover:bg-brand-900 transition-colors"
          >
            Begin Assessment
          </button>
        </div>
      </div>
    </div>
  );
}

/* ── Confirmation Modal ── */
function ConfirmModal({ onConfirm, onCancel, title, message, confirmText, loading }: {
  onConfirm: () => void;
  onCancel: () => void;
  title: string;
  message: string;
  confirmText: string;
  loading?: boolean;
}) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="fixed inset-0 bg-black/40 backdrop-blur-sm" onClick={onCancel} />
      <div className="relative bg-white rounded-2xl shadow-xl border border-gray-200 p-6 sm:p-8 max-w-md w-full">
        <h2 className="text-lg font-bold text-gray-900 mb-2">{title}</h2>
        <p className="text-sm text-gray-500 leading-relaxed mb-6">{message}</p>
        <div className="flex gap-3">
          <button
            onClick={onCancel}
            disabled={loading}
            className="flex-1 px-4 py-2.5 rounded-xl bg-gray-100 text-gray-700 text-sm font-medium hover:bg-gray-200 transition-colors disabled:opacity-50"
          >
            Go Back
          </button>
          <button
            onClick={onConfirm}
            disabled={loading}
            className="flex-1 px-4 py-2.5 rounded-xl bg-brand-800 text-white text-sm font-semibold hover:bg-brand-900 transition-colors disabled:opacity-50 flex items-center justify-center gap-2"
          >
            {loading && <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />}
            {confirmText}
          </button>
        </div>
      </div>
    </div>
  );
}

/* ── Section Transition ── */
function SectionTransition({ onContinue }: { onContinue: () => void }) {
  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center px-4">
      <div className="max-w-md w-full text-center">
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 sm:p-8">
          <div className="w-14 h-14 rounded-full bg-brand-50 text-brand-600 flex items-center justify-center mx-auto mb-5">
            <svg className="w-7 h-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
            </svg>
          </div>
          <h2 className="text-xl font-bold text-gray-900 mb-2">SJT Complete!</h2>
          <p className="text-gray-500 text-sm leading-relaxed mb-6">
            Great work! Now let&#39;s move to the essay section. You&#39;ll answer 5 reflective questions
            about your leadership experiences and perspective.
          </p>
          <div className="flex items-center justify-center gap-4 text-sm text-gray-400 mb-6">
            <div className="flex items-center gap-1.5">
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              ~15 minutes
            </div>
            <div className="w-px h-4 bg-gray-200" />
            <div>5 questions</div>
          </div>
          <button
            onClick={onContinue}
            className="w-full rounded-xl bg-brand-800 py-3.5 font-semibold text-white text-sm hover:bg-brand-900 transition-colors"
          >
            Continue to Essays
          </button>
        </div>
      </div>
    </div>
  );
}

/* ── Main Test Page ── */
export default function TestPage() {
  const t = useTranslations('test');
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) ?? 'en';
  const { user, _hasHydrated } = useAuthStore();

  const [profileCompleted, setProfileCompleted] = useState<boolean | null>(null);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [attemptId, setAttemptId] = useState<string | null>(null);
  const [currentIndex, setCurrentIndex] = useState(0);
  const [rankings, setRankings] = useState<Rankings>({});
  const [loading, setLoading] = useState(true);
  const [initError, setInitError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const lastSavedRef = useRef(0);

  // Phases: welcome → sjt → transition → essay
  const [phase, setPhase] = useState<'welcome' | 'sjt' | 'transition' | 'essay'>('welcome');
  const [essayQuestions, setEssayQuestions] = useState<EssayQuestion[]>([]);
  const [essayIndex, setEssayIndex] = useState(0);
  const [essayResponses, setEssayResponses] = useState<Record<string, string>>({});

  // Confirm dialog
  const [showConfirm, setShowConfirm] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  // Proctoring
  const proctoringRef = useRef({
    tab_switches: 0,
    copy_events: 0,
    paste_events: 0,
    focus_lost: 0,
    start_time: '',
  });

  // Timer
  const [elapsedSeconds, setElapsedSeconds] = useState(0);
  const timerStartRef = useRef<number | null>(null);
  const timerIntervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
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
      } catch (err: unknown) {
        const axiosErr = err as { response?: { data?: { error?: string }; status?: number } };
        if (axiosErr?.response?.status === 401) {
          router.push('/login');
          return;
        }
        setInitError(axiosErr?.response?.data?.error ?? 'Failed to initialize test. Please try again.');
      } finally {
        setLoading(false);
      }
    }
    init();
  }, [_hasHydrated, user, locale, router]);

  // Proctoring listeners
  useEffect(() => {
    if (phase !== 'sjt' && phase !== 'essay') return;

    if (!proctoringRef.current.start_time) {
      proctoringRef.current.start_time = new Date().toISOString();
    }

    // Start timer
    if (!timerStartRef.current) {
      timerStartRef.current = Date.now();
    }
    timerIntervalRef.current = setInterval(() => {
      if (timerStartRef.current) {
        setElapsedSeconds(Math.floor((Date.now() - timerStartRef.current) / 1000));
      }
    }, 1000);

    function onVisibilityChange() {
      if (document.hidden) {
        proctoringRef.current.tab_switches++;
      }
    }
    function onCopy() {
      proctoringRef.current.copy_events++;
    }
    function onPaste() {
      proctoringRef.current.paste_events++;
    }
    function onBlur() {
      proctoringRef.current.focus_lost++;
    }

    document.addEventListener('visibilitychange', onVisibilityChange);
    document.addEventListener('copy', onCopy);
    document.addEventListener('paste', onPaste);
    window.addEventListener('blur', onBlur);

    return () => {
      if (timerIntervalRef.current) clearInterval(timerIntervalRef.current);
      document.removeEventListener('visibilitychange', onVisibilityChange);
      document.removeEventListener('copy', onCopy);
      document.removeEventListener('paste', onPaste);
      window.removeEventListener('blur', onBlur);
    };
  }, [phase]);

  function formatTime(seconds: number): string {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    const mm = String(m).padStart(2, '0');
    const ss = String(s).padStart(2, '0');
    return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
  }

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

    if (nextIndex % 5 === 0 || nextIndex >= questions.length) {
      await autoSave(nextIndex);
    }

    if (nextIndex >= questions.length) {
      if (attemptId) {
        const remaining = questions
          .slice(lastSavedRef.current)
          .filter((q) => rankings[q.id])
          .map((q) => ({ question_id: q.id, rankings: rankings[q.id] }));
        if (remaining.length > 0) {
          await submitAnswers(attemptId, remaining);
        }
        try {
          const eqs = await getEssayQuestions();
          if (eqs && eqs.length > 0) {
            setEssayQuestions(eqs);
            setEssayIndex(0);
            setPhase('transition');
            return;
          }
        } catch {
          // No essay questions — skip to completion
        }
        const timeSpent = timerStartRef.current ? Math.floor((Date.now() - timerStartRef.current) / 1000) : 0;
        await saveProctoring(attemptId, { time_spent_seconds: timeSpent, proctoring_flags: proctoringRef.current });
        await completeAttempt(attemptId);
        router.push(`/test/complete?attempt=${attemptId}`);
      }
      return;
    }

    setCurrentIndex(nextIndex);
  }

  function handlePrev() {
    if (currentIndex > 0) setCurrentIndex(currentIndex - 1);
  }

  async function handleEssaySubmit() {
    if (!attemptId) return;
    setSubmitting(true);
    try {
      const answers = essayQuestions
        .filter((eq) => essayResponses[eq.id]?.trim())
        .map((eq) => ({ essay_question_id: eq.id, response: essayResponses[eq.id] }));
      if (answers.length > 0) {
        await submitEssays(attemptId, answers);
      }
      const timeSpent = timerStartRef.current ? Math.floor((Date.now() - timerStartRef.current) / 1000) : 0;
      await saveProctoring(attemptId, { time_spent_seconds: timeSpent, proctoring_flags: proctoringRef.current });
      await completeAttempt(attemptId);
      router.push(`/test/complete?attempt=${attemptId}`);
    } finally {
      setSubmitting(false);
      setShowConfirm(false);
    }
  }

  async function handleEssayNext() {
    const nextEssay = essayIndex + 1;
    if (nextEssay >= essayQuestions.length) {
      setShowConfirm(true);
      return;
    }
    setEssayIndex(nextEssay);
  }

  function handleEssayPrev() {
    if (essayIndex > 0) setEssayIndex(essayIndex - 1);
  }

  const isLast = currentIndex === questions.length - 1;
  const progress = questions.length > 0 ? ((currentIndex + 1) / questions.length) * 100 : 0;
  const answeredCount = Object.keys(rankings).length;

  // Loading
  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="flex flex-col items-center gap-3">
          <div className="w-8 h-8 border-2 border-brand-600 border-t-transparent rounded-full animate-spin" />
          <div className="text-gray-500 text-sm">Preparing your assessment...</div>
        </div>
      </div>
    );
  }

  // Error
  if (initError) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center px-4">
        <div className="max-w-md text-center">
          <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-8">
            <div className="w-12 h-12 bg-red-50 rounded-full flex items-center justify-center mx-auto mb-4">
              <svg className="w-6 h-6 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z" />
              </svg>
            </div>
            <h2 className="text-lg font-semibold text-gray-900 mb-2">Something went wrong</h2>
            <p className="text-sm text-gray-500 mb-6">{initError}</p>
            <div className="flex gap-3 justify-center">
              <Link href="/portal" className="px-5 py-2.5 rounded-xl bg-gray-100 text-gray-700 hover:bg-gray-200 transition-colors text-sm font-medium">
                Back to Portal
              </Link>
              <button
                onClick={() => window.location.reload()}
                className="px-5 py-2.5 rounded-xl bg-brand-800 text-white hover:bg-brand-900 transition-colors text-sm font-semibold"
              >
                Try Again
              </button>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // Profile step
  if (profileCompleted === false) {
    return <ProfileStep onComplete={() => setProfileCompleted(true)} />;
  }

  // Welcome screen
  if (phase === 'welcome') {
    return <WelcomeScreen onStart={() => setPhase('sjt')} questionCount={questions.length} />;
  }

  // Section transition: SJT → Essays
  if (phase === 'transition') {
    return <SectionTransition onContinue={() => setPhase('essay')} />;
  }

  // Essay phase
  if (phase === 'essay' && essayQuestions.length > 0) {
    const currentEssay = essayQuestions[essayIndex];
    const essayProgress = ((essayIndex + 1) / essayQuestions.length) * 100;
    const isLastEssay = essayIndex === essayQuestions.length - 1;
    const currentResponse = essayResponses[currentEssay?.id] ?? '';
    const wordCount = currentResponse.trim().split(/\s+/).filter(Boolean).length;

    return (
      <div className="min-h-screen bg-gray-50">
        {showConfirm && (
          <ConfirmModal
            title="Submit Your Assessment"
            message="You're about to submit your final answers. Once submitted, you cannot make changes. Your responses will be analyzed by our AI system across 10 leadership dimensions."
            confirmText={submitting ? 'Submitting...' : 'Submit Assessment'}
            loading={submitting}
            onConfirm={handleEssaySubmit}
            onCancel={() => setShowConfirm(false)}
          />
        )}

        <div className="fixed top-0 left-0 right-0 z-10 bg-white border-b border-gray-200">
          <div className="h-1 bg-brand-600 transition-all duration-500 ease-out" style={{ width: `${essayProgress}%` }} />
          <div className="max-w-3xl mx-auto px-4 sm:px-6 py-3 flex items-center justify-between text-sm">
            <div className="flex items-center gap-3">
              <span className="font-medium text-gray-900">Essay {essayIndex + 1}/{essayQuestions.length}</span>
              <span className="text-xs text-brand-600 bg-brand-50 px-2.5 py-0.5 rounded-full font-medium">Part 2: Written Response</span>
            </div>
            <div className="flex items-center gap-3">
              <span className="text-xs text-gray-400 font-mono">{formatTime(elapsedSeconds)}</span>
              {saving && <span className="text-xs text-gray-400">Saving...</span>}
            </div>
          </div>
        </div>

        <div className="max-w-3xl mx-auto px-4 sm:px-6 pt-20 pb-32">
          <EssayCard
            question={currentEssay}
            value={currentResponse}
            onChange={(v) => setEssayResponses((prev) => ({ ...prev, [currentEssay.id]: v }))}
            current={essayIndex + 1}
            total={essayQuestions.length}
          />
          <div className="flex items-center justify-between mt-2 text-xs text-gray-400 px-1">
            <span>{wordCount} words</span>
            <span>{wordCount < 50 ? 'Aim for at least 100 words' : wordCount < 100 ? 'Good start, keep going' : 'Great length'}</span>
          </div>
        </div>

        <div className="fixed bottom-0 left-0 right-0 bg-white border-t border-gray-200">
          <div className="max-w-3xl mx-auto px-4 sm:px-6 py-4 flex items-center justify-between">
            <button
              onClick={handleEssayPrev}
              disabled={essayIndex === 0}
              className="px-5 py-2.5 rounded-xl bg-gray-100 text-gray-700 hover:bg-gray-200 disabled:opacity-40 disabled:cursor-not-allowed transition-colors font-medium text-sm"
            >
              Previous
            </button>
            <button
              onClick={handleEssayNext}
              disabled={!currentResponse.trim()}
              className="px-6 py-2.5 rounded-xl bg-brand-800 text-white font-semibold hover:bg-brand-900 disabled:opacity-40 disabled:cursor-not-allowed transition-colors text-sm"
            >
              {isLastEssay ? 'Review & Submit' : 'Next'}
            </button>
          </div>
        </div>
      </div>
    );
  }

  // SJT Phase
  if (!currentQuestion) return null;

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Progress header */}
      <div className="fixed top-0 left-0 right-0 z-10 bg-white border-b border-gray-200">
        <div className="h-1 bg-brand-600 transition-all duration-500 ease-out" style={{ width: `${progress}%` }} />
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-3 flex items-center justify-between text-sm">
          <div className="flex items-center gap-3">
            <span className="font-medium text-gray-900">
              {currentIndex + 1}/{questions.length}
            </span>
            <span className="text-xs text-brand-600 bg-brand-50 px-2.5 py-0.5 rounded-full font-medium">
              Part 1: SJT
            </span>
            <span className="text-xs text-gray-400 hidden sm:inline">
              {currentQuestion.dimension ? `Dim ${currentQuestion.dimension}` : ''}
            </span>
          </div>
          <div className="flex items-center gap-3">
            {saving && (
              <span className="text-xs text-brand-600 flex items-center gap-1.5">
                <div className="w-3 h-3 border-2 border-brand-600 border-t-transparent rounded-full animate-spin" />
                Saving
              </span>
            )}
            <span className="text-xs text-gray-400 font-mono">{formatTime(elapsedSeconds)}</span>
            <span className="text-xs text-gray-400">{answeredCount} answered</span>
          </div>
        </div>
      </div>

      <div className="max-w-3xl mx-auto px-4 sm:px-6 pt-20 pb-32">
        <QuestionCard
          question={currentQuestion}
          rankings={currentRankings}
          onChange={handleRankChange}
          total={questions.length}
        />
      </div>

      {/* Nav buttons */}
      <div className="fixed bottom-0 left-0 right-0 bg-white border-t border-gray-200">
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-4 flex items-center justify-between">
          <button
            onClick={handlePrev}
            disabled={currentIndex === 0}
            className="px-5 py-2.5 rounded-xl bg-gray-100 text-gray-700 hover:bg-gray-200 disabled:opacity-40 disabled:cursor-not-allowed transition-colors font-medium text-sm"
          >
            {t('prev')}
          </button>
          <div className="hidden sm:flex items-center gap-1">
            {Array.from({ length: Math.min(10, questions.length) }, (_, i) => {
              const blockSize = Math.ceil(questions.length / 10);
              const blockStart = i * blockSize;
              const blockEnd = Math.min(blockStart + blockSize, questions.length);
              const blockAnswered = questions.slice(blockStart, blockEnd).filter((q) => rankings[q.id]).length;
              const blockTotal = blockEnd - blockStart;
              const isCurrent = currentIndex >= blockStart && currentIndex < blockEnd;
              return (
                <div
                  key={i}
                  className={`w-6 h-1.5 rounded-full transition-all ${
                    blockAnswered === blockTotal
                      ? 'bg-brand-500'
                      : blockAnswered > 0
                        ? 'bg-brand-200'
                        : 'bg-gray-200'
                  } ${isCurrent ? 'ring-1 ring-brand-400 ring-offset-1' : ''}`}
                />
              );
            })}
          </div>
          <button
            onClick={handleNext}
            disabled={!allRanked}
            className="px-6 py-2.5 rounded-xl bg-brand-800 text-white font-semibold hover:bg-brand-900 disabled:opacity-40 disabled:cursor-not-allowed transition-colors text-sm"
          >
            {isLast ? t('submit') : t('next')}
          </button>
        </div>
      </div>
    </div>
  );
}
