'use client';
import { useTranslations } from 'next-intl';
import Link from 'next/link';
import { Header } from '@/components/Header';

function FeatureCard({ icon, title, desc }: { icon: React.ReactNode; title: string; desc: string }) {
  return (
    <div className="bg-white rounded-2xl p-6 sm:p-8 shadow-sm border border-gray-100 hover:shadow-md hover:border-brand-100 transition-all group">
      <div className="w-10 h-10 rounded-xl bg-brand-50 text-brand-600 flex items-center justify-center mb-4 group-hover:bg-brand-100 transition-colors">
        {icon}
      </div>
      <h3 className="text-lg font-semibold text-gray-900 mb-2">{title}</h3>
      <p className="text-gray-500 text-sm leading-relaxed">{desc}</p>
    </div>
  );
}

function StatBlock({ value, label }: { value: string; label: string }) {
  return (
    <div className="text-center px-4">
      <div className="text-3xl sm:text-4xl font-bold text-brand-800">{value}</div>
      <div className="text-xs sm:text-sm text-gray-500 mt-1">{label}</div>
    </div>
  );
}

function StepItem({ number, title, desc }: { number: string; title: string; desc: string }) {
  return (
    <div className="flex gap-4">
      <div className="w-10 h-10 rounded-full bg-brand-800 text-white flex items-center justify-center text-sm font-bold shrink-0">
        {number}
      </div>
      <div>
        <h3 className="font-semibold text-gray-900 mb-1">{title}</h3>
        <p className="text-sm text-gray-500 leading-relaxed">{desc}</p>
      </div>
    </div>
  );
}

export default function LandingPage() {
  const t = useTranslations();

  return (
    <div className="min-h-screen bg-white text-gray-900">
      <Header />

      {/* Hero */}
      <section className="relative overflow-hidden">
        <div className="absolute inset-0 bg-gradient-to-br from-brand-50 via-white to-brand-50/50" />
        <div className="relative max-w-6xl mx-auto px-4 sm:px-6 py-16 sm:py-28 flex flex-col items-center text-center gap-6 sm:gap-8">
          <div className="inline-flex items-center gap-2 rounded-full border border-brand-200 bg-brand-50 px-4 py-1.5 text-xs font-medium text-brand-700">
            <span className="w-1.5 h-1.5 rounded-full bg-brand-500 animate-pulse" />
            inVision U Candidate Assessment Platform
          </div>
          <h1 className="text-3xl sm:text-5xl font-extrabold leading-tight max-w-3xl text-gray-900 tracking-tight">
            {t('landing.title')}
          </h1>
          <p className="text-lg sm:text-xl text-gray-500 max-w-2xl leading-relaxed">
            {t('landing.subtitle')}
          </p>
          <div className="flex flex-col sm:flex-row gap-3">
            <Link
              href="/login"
              className="rounded-xl bg-brand-800 px-8 py-4 text-base font-semibold text-white hover:bg-brand-900 transition-colors shadow-lg shadow-brand-800/20"
            >
              {t('landing.cta')}
            </Link>
            <Link
              href="#how-it-works"
              className="rounded-xl bg-white border border-gray-200 px-8 py-4 text-base font-semibold text-gray-700 hover:bg-gray-50 transition-colors"
            >
              Learn More
            </Link>
          </div>
        </div>
      </section>

      {/* Stats */}
      <section className="border-y border-gray-100 bg-gray-50/50">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 py-10 sm:py-12 flex flex-wrap items-center justify-around gap-6">
          <StatBlock value="99.7%" label="Time Saved vs Manual" />
          <div className="w-px h-12 bg-gray-200 hidden sm:block" />
          <StatBlock value="100" label="SJT Scenarios" />
          <div className="w-px h-12 bg-gray-200 hidden sm:block" />
          <StatBlock value="10" label="Dimensions Scored" />
          <div className="w-px h-12 bg-gray-200 hidden sm:block" />
          <StatBlock value="&lt;2min" label="AI Processing Time" />
        </div>
      </section>

      {/* Features */}
      <section className="max-w-6xl mx-auto px-4 sm:px-6 py-16 sm:py-24">
        <div className="text-center mb-12 sm:mb-14">
          <h2 className="text-2xl sm:text-3xl font-bold text-gray-900 mb-3">Comprehensive Assessment</h2>
          <p className="text-gray-500 max-w-lg mx-auto text-sm sm:text-base">
            A multi-dimensional evaluation designed to identify leadership potential while accounting for educational context
          </p>
        </div>
        <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
          <FeatureCard
            icon={<svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}><path strokeLinecap="round" strokeLinejoin="round" d="M3.75 3v11.25A2.25 2.25 0 006 16.5h2.25M3.75 3h-1.5m1.5 0h16.5m0 0h1.5m-1.5 0v11.25A2.25 2.25 0 0118 16.5h-2.25m-7.5 0h7.5m-7.5 0l-1 3m8.5-3l1 3m0 0l.5 1.5m-.5-1.5h-9.5m0 0l-.5 1.5" /></svg>}
            title={t('landing.features.sjt')}
            desc={t('landing.features.sjtDesc')}
          />
          <FeatureCard
            icon={<svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}><path strokeLinecap="round" strokeLinejoin="round" d="M9.813 15.904L9 18.75l-.813-2.846a4.5 4.5 0 00-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 003.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 003.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 00-3.09 3.09zM18.259 8.715L18 9.75l-.259-1.035a3.375 3.375 0 00-2.455-2.456L14.25 6l1.036-.259a3.375 3.375 0 002.455-2.456L18 2.25l.259 1.035a3.375 3.375 0 002.455 2.456L21.75 6l-1.036.259a3.375 3.375 0 00-2.455 2.456z" /></svg>}
            title={t('landing.features.ai')}
            desc={t('landing.features.aiDesc')}
          />
          <FeatureCard
            icon={<svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}><path strokeLinecap="round" strokeLinejoin="round" d="M10.5 6a7.5 7.5 0 107.5 7.5h-7.5V6z" /><path strokeLinecap="round" strokeLinejoin="round" d="M13.5 10.5H21A7.5 7.5 0 0013.5 3v7.5z" /></svg>}
            title={t('landing.features.radar')}
            desc={t('landing.features.radarDesc')}
          />
        </div>
      </section>

      {/* How it works */}
      <section id="how-it-works" className="bg-gray-50 border-y border-gray-100">
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-16 sm:py-24">
          <div className="text-center mb-12">
            <h2 className="text-2xl sm:text-3xl font-bold text-gray-900 mb-3">How It Works</h2>
            <p className="text-gray-500 text-sm sm:text-base">Four simple steps from registration to results</p>
          </div>
          <div className="space-y-8">
            <StepItem number="1" title="Register & Build Your Profile" desc="Create an account and tell us about your educational background. This information powers our Distance Traveled algorithm for fair scoring." />
            <StepItem number="2" title="Complete the SJT Assessment" desc="Respond to 100 situational judgment scenarios by ranking 4 options from most to least effective. Auto-saves every 5 questions." />
            <StepItem number="3" title="Write Your Essays" desc="Answer 5 reflective essay questions about leadership experiences. Our AI evaluates critical thinking, argumentation, and specificity." />
            <StepItem number="4" title="AI-Powered Analysis" desc="Your responses are scored across 10 leadership dimensions, adjusted for educational context, and flagged for committee review." />
          </div>
        </div>
      </section>

      {/* Distance Traveled section */}
      <section className="bg-brand-900 text-white">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-16 sm:py-24">
          <div className="max-w-2xl">
            <div className="text-brand-300 font-semibold text-xs uppercase tracking-wider mb-4">
              Distance Traveled
            </div>
            <h2 className="text-2xl sm:text-3xl font-bold mb-6">
              Every candidate&#39;s journey is different
            </h2>
            <p className="text-brand-100 leading-relaxed mb-8 text-sm sm:text-base">
              Our assessment adjusts scores based on educational context — school type,
              region, and language background. A student from a rural school who scores 70
              may have overcome more barriers than a student from an elite school who scores 80.
            </p>
            <div className="grid grid-cols-3 gap-3 sm:gap-6">
              <div className="bg-brand-800/50 rounded-xl p-4 sm:p-5 border border-brand-700/50">
                <div className="text-xl sm:text-2xl font-bold text-brand-300 mb-1">45%</div>
                <div className="text-xs sm:text-sm text-brand-200">School Type</div>
              </div>
              <div className="bg-brand-800/50 rounded-xl p-4 sm:p-5 border border-brand-700/50">
                <div className="text-xl sm:text-2xl font-bold text-brand-300 mb-1">33%</div>
                <div className="text-xs sm:text-sm text-brand-200">Region</div>
              </div>
              <div className="bg-brand-800/50 rounded-xl p-4 sm:p-5 border border-brand-700/50">
                <div className="text-xl sm:text-2xl font-bold text-brand-300 mb-1">22%</div>
                <div className="text-xs sm:text-sm text-brand-200">Access</div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="max-w-6xl mx-auto px-4 sm:px-6 py-16 sm:py-24 text-center">
        <h2 className="text-2xl sm:text-3xl font-bold text-gray-900 mb-4">Ready to begin?</h2>
        <p className="text-gray-500 mb-8 max-w-md mx-auto">
          Create your account and start the assessment. The entire process takes about 45-60 minutes.
        </p>
        <Link
          href="/login"
          className="inline-flex rounded-xl bg-brand-800 px-8 py-4 text-base font-semibold text-white hover:bg-brand-900 transition-colors shadow-lg shadow-brand-800/20"
        >
          Get Started
        </Link>
      </section>

      {/* Footer */}
      <footer className="border-t border-gray-100 bg-gray-50">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-8 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <div className="w-6 h-6 bg-brand-800 rounded flex items-center justify-center">
              <span className="text-white font-bold text-xs">iU</span>
            </div>
            <span className="text-sm font-semibold text-gray-900">inVision U</span>
          </div>
          <span className="text-sm text-gray-400">
            &copy; {new Date().getFullYear()} inVision University. All rights reserved.
          </span>
        </div>
      </footer>
    </div>
  );
}
