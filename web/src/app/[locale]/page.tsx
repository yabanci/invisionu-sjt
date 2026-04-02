import { useTranslations } from 'next-intl';
import Link from 'next/link';

function FeatureCard({ icon, title, desc }: { icon: string; title: string; desc: string }) {
  return (
    <div className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-3">
      <span className="text-4xl">{icon}</span>
      <h3 className="text-lg font-semibold text-white">{title}</h3>
      <p className="text-gray-400 text-sm leading-relaxed">{desc}</p>
    </div>
  );
}

export default function LandingPage() {
  const t = useTranslations();

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      {/* Header */}
      <header className="border-b border-gray-800">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <span className="text-xl font-bold text-indigo-400">inVision U</span>
          <nav className="flex items-center gap-6 text-sm">
            <Link href={"/login"} className="text-gray-300 hover:text-white transition-colors">
              {t('nav.login')}
            </Link>
            <Link
              href={"/dashboard"}
              className="text-gray-300 hover:text-white transition-colors"
            >
              {t('nav.dashboard')}
            </Link>
          </nav>
        </div>
      </header>

      {/* Hero */}
      <section className="max-w-6xl mx-auto px-6 py-24 flex flex-col items-center text-center gap-8">
        <div className="inline-flex items-center gap-2 rounded-full border border-indigo-500/30 bg-indigo-500/10 px-4 py-1.5 text-xs text-indigo-400">
          Powered by Claude AI
        </div>
        <h1 className="text-5xl font-extrabold leading-tight max-w-3xl">
          {t('landing.title')}
        </h1>
        <p className="text-xl text-gray-400 max-w-2xl leading-relaxed">{t('landing.subtitle')}</p>
        <Link
          href={"/login"}
          className="rounded-lg bg-indigo-600 px-8 py-4 text-lg font-semibold hover:bg-indigo-500 transition-colors shadow-lg shadow-indigo-500/25"
        >
          {t('landing.cta')} →
        </Link>
      </section>

      {/* Features */}
      <section className="max-w-6xl mx-auto px-6 pb-24">
        <div className="grid md:grid-cols-3 gap-6">
          <FeatureCard
            icon="🤖"
            title={t('landing.features.ai')}
            desc={t('landing.features.aiDesc')}
          />
          <FeatureCard
            icon="🎯"
            title={t('landing.features.sjt')}
            desc={t('landing.features.sjtDesc')}
          />
          <FeatureCard
            icon="📊"
            title={t('landing.features.radar')}
            desc={t('landing.features.radarDesc')}
          />
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-gray-800 py-8">
        <div className="max-w-6xl mx-auto px-6 text-sm text-gray-500">
          <span>© 2025 inVision U</span>
        </div>
      </footer>
    </div>
  );
}
