'use client';
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { Header } from '@/components/Header';
import { OnboardingTour } from '@/components/OnboardingTour';
import { getProfile, getMyStatus, type UserProfile } from '@/lib/api';
import { useAuthStore } from '@/store/auth';

function StepCard({
  step,
  title,
  description,
  status,
  active,
}: {
  step: number;
  title: string;
  description: string;
  status: 'completed' | 'active' | 'locked';
  active?: boolean;
}) {
  return (
    <div
      className={`relative flex gap-4 p-5 rounded-xl border transition-all ${
        status === 'completed'
          ? 'border-brand-200 bg-brand-50/50'
          : status === 'active'
            ? 'border-brand-300 bg-white shadow-sm ring-1 ring-brand-100'
            : 'border-gray-200 bg-gray-50 opacity-60'
      }`}
    >
      <div
        className={`w-10 h-10 rounded-full flex items-center justify-center shrink-0 text-sm font-bold ${
          status === 'completed'
            ? 'bg-brand-600 text-white'
            : status === 'active'
              ? 'bg-brand-100 text-brand-700 ring-2 ring-brand-200'
              : 'bg-gray-200 text-gray-400'
        }`}
      >
        {status === 'completed' ? (
          <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
          </svg>
        ) : (
          step
        )}
      </div>
      <div className="flex-1 min-w-0">
        <div className="text-sm font-semibold text-gray-900">{title}</div>
        <div className="text-xs text-gray-500 mt-0.5 leading-relaxed">{description}</div>
      </div>
    </div>
  );
}

function InfoCard({ icon, title, value }: { icon: React.ReactNode; title: string; value: string }) {
  return (
    <div className="flex items-start gap-3 p-4 rounded-xl bg-gray-50 border border-gray-100">
      <div className="w-8 h-8 rounded-lg bg-brand-100 text-brand-700 flex items-center justify-center shrink-0">
        {icon}
      </div>
      <div>
        <div className="text-xs text-gray-400 mb-0.5">{title}</div>
        <div className="text-sm font-medium text-gray-900">{value}</div>
      </div>
    </div>
  );
}

export default function CandidatePortalPage() {
  const router = useRouter();
  const { user, _hasHydrated } = useAuthStore();
  const [profile, setProfile] = useState<UserProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [hasAnalysis, setHasAnalysis] = useState(false);
  const [completedAttemptId, setCompletedAttemptId] = useState<string | null>(null);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (user.role !== 'candidate') {
      router.push('/dashboard');
      return;
    }

    async function load() {
      try {
        const p = await getProfile();
        setProfile(p);
      } catch {
        // profile fetch failed
      }
      try {
        const status = await getMyStatus();
        if (status.attempt_id && status.completed) {
          setCompletedAttemptId(status.attempt_id);
          if (status.has_scores) {
            setHasAnalysis(true);
          }
        }
      } catch {
        // status not available
      }
      setLoading(false);
    }
    load();
  }, [_hasHydrated, user, router]);

  const profileDone = profile?.profile_completed === true;
  const testStep = profileDone ? 'active' : 'locked';

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-12">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-48" />
            <div className="h-4 bg-gray-200 rounded w-72" />
            <div className="h-32 bg-gray-200 rounded-xl mt-8" />
            <div className="h-32 bg-gray-200 rounded-xl" />
            <div className="h-32 bg-gray-200 rounded-xl" />
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="max-w-3xl mx-auto px-4 sm:px-6 py-8 sm:py-12">
        {/* Welcome */}
        <div className="mb-8" id="portal-welcome">
          <h1 className="text-2xl sm:text-3xl font-bold text-gray-900">
            Welcome{user?.name ? `, ${user.name.split(' ')[0]}` : ''}
          </h1>
          <p className="text-gray-500 mt-1">
            Complete each step below to finish your candidate assessment.
          </p>
        </div>

        {/* Journey Steps */}
        <div className="space-y-3 mb-10" id="portal-profile">
          <StepCard
            step={1}
            title="Complete Your Profile"
            description="Tell us about your educational background. This information helps us understand the context of your achievements."
            status={profileDone ? 'completed' : 'active'}
          />
          <StepCard
            step={2}
            title="Situational Judgment Test"
            description="100 leadership scenarios — rank 4 response options from most to least effective. Takes about 30-40 minutes."
            status={testStep as 'completed' | 'active' | 'locked'}
          />
          <StepCard
            step={3}
            title="Essay Responses"
            description="5 reflective essay questions about your experiences and leadership perspective. Takes about 15-20 minutes."
            status="locked"
          />
          <StepCard
            step={4}
            title="AI-Powered Analysis"
            description="Our system scores your responses across 10 leadership dimensions and adjusts for educational context."
            status="locked"
          />
        </div>

        {/* CTA */}
        <div className="bg-white rounded-2xl border border-gray-200 shadow-sm p-6 sm:p-8" id="portal-assessment">
          {!profileDone ? (
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
              <div>
                <h2 className="text-lg font-semibold text-gray-900">Step 1: Your Background</h2>
                <p className="text-sm text-gray-500 mt-1">
                  We need a few details about your school and region to fairly evaluate your results.
                </p>
              </div>
              <Link
                href="/test"
                className="shrink-0 rounded-xl bg-brand-800 px-6 py-3 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
              >
                Complete Profile
              </Link>
            </div>
          ) : (
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
              <div>
                <h2 className="text-lg font-semibold text-gray-900">Ready for the Assessment</h2>
                <p className="text-sm text-gray-500 mt-1">
                  Your profile is complete. Start the Situational Judgment Test when you&#39;re ready.
                </p>
              </div>
              <Link
                href="/test"
                className="shrink-0 rounded-xl bg-brand-800 px-6 py-3 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
              >
                Start Assessment
              </Link>
            </div>
          )}
        </div>

        {/* Interview Preparation */}
        {hasAnalysis && completedAttemptId && (
          <div className="bg-white rounded-2xl border border-gray-200 shadow-sm p-6 sm:p-8 mt-6">
            <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
              <div>
                <div className="flex items-center gap-2 mb-1">
                  <h2 className="text-lg font-semibold text-gray-900">Interview Preparation</h2>
                  <span className="text-xs font-medium text-brand-700 bg-brand-50 border border-brand-200 px-2 py-0.5 rounded-full">Optional</span>
                </div>
                <p className="text-sm text-gray-500 mt-1">
                  Practice with our AI interviewer. It will ask questions tailored to your specific results — helping you prepare for the committee interview. The transcript is shared with reviewers.
                </p>
              </div>
              <Link
                href={`/interview?attempt=${completedAttemptId}`}
                className="shrink-0 rounded-xl bg-brand-800 px-6 py-3 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm flex items-center gap-2"
              >
                <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                </svg>
                Start Practice
              </Link>
            </div>
          </div>
        )}

        {/* What to Expect */}
        <div className="mt-10" id="portal-results">
          <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">What to Expect</h2>
          <div className="grid sm:grid-cols-2 gap-3">
            <InfoCard
              icon={<svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>}
              title="Duration"
              value="~45-60 minutes total"
            />
            <InfoCard
              icon={<svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" /></svg>}
              title="Sections"
              value="100 SJT questions + 5 essays"
            />
            <InfoCard
              icon={<svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" /></svg>}
              title="Fair Scoring"
              value="Adjusted for educational context"
            />
            <InfoCard
              icon={<svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" /></svg>}
              title="AI Analysis"
              value="10 leadership dimensions scored"
            />
          </div>
        </div>

        {/* Distance Traveled explanation */}
        <div className="mt-10 rounded-2xl bg-brand-900 text-white p-6 sm:p-8">
          <div className="text-brand-300 text-xs font-semibold uppercase tracking-wider mb-2">Distance Traveled</div>
          <h3 className="text-lg font-bold mb-3">Why we ask about your background</h3>
          <p className="text-brand-100 text-sm leading-relaxed">
            Not every candidate starts from the same place. A student from a rural school who demonstrates strong leadership
            may have overcome more barriers than someone from an elite institution. Our Distance Traveled algorithm fairly
            adjusts scores to recognize the journey, not just the destination.
          </p>
        </div>
      </div>

      <OnboardingTour role="candidate" />
    </div>
  );
}
