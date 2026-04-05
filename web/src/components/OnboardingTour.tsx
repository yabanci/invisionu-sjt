'use client';
import { useEffect, useState, useCallback } from 'react';
import { getPreferences, markOnboardingSeen } from '@/lib/api';

interface TourStep {
  targetId: string;
  title: string;
  description: string;
}

const CANDIDATE_STEPS: TourStep[] = [
  { targetId: 'portal-welcome', title: 'Welcome to your portal', description: 'This is your home base for the entire assessment process.' },
  { targetId: 'portal-profile', title: 'Complete your profile here', description: 'Tell us about your background so we can fairly evaluate your results.' },
  { targetId: 'portal-assessment', title: 'Then start the assessment', description: 'Once your profile is done, you can begin the Situational Judgment Test.' },
  { targetId: 'portal-results', title: 'Your results appear here', description: 'After completing the test, your AI-powered analysis will show up here.' },
];

const COMMITTEE_STEPS: TourStep[] = [
  { targetId: 'dashboard-title', title: 'This is the candidate dashboard', description: 'View all candidates and their assessment results in one place.' },
  { targetId: 'dashboard-candidates', title: 'Click to view profiles', description: 'Click on any candidate to see their detailed assessment report.' },
  { targetId: 'dashboard-filters', title: 'Use these to shortlist', description: 'Filter and sort candidates by status, scores, and more.' },
  { targetId: 'dashboard-compare', title: 'Compare candidates here', description: 'Select up to 3 candidates and compare them side by side.' },
];

interface Props {
  role: 'candidate' | 'committee';
}

export function OnboardingTour({ role }: Props) {
  const [visible, setVisible] = useState(false);
  const [currentStep, setCurrentStep] = useState(0);
  const [tooltipPos, setTooltipPos] = useState<{ top: number; left: number; arrowDir: 'up' | 'down' }>({ top: 0, left: 0, arrowDir: 'down' });

  const steps = role === 'candidate' ? CANDIDATE_STEPS : COMMITTEE_STEPS;
  const step = steps[currentStep];

  useEffect(() => {
    getPreferences()
      .then((prefs) => {
        if (!prefs.onboarding_seen) {
          setVisible(true);
        }
      })
      .catch(() => {
        // preferences not available, skip tour
      });
  }, []);

  const positionTooltip = useCallback(() => {
    if (!step) return;
    const el = document.getElementById(step.targetId);
    if (!el) {
      setTooltipPos({ top: window.innerHeight / 2 - 80, left: window.innerWidth / 2 - 150, arrowDir: 'up' });
      return;
    }
    const rect = el.getBoundingClientRect();
    const tooltipWidth = Math.min(320, window.innerWidth - 32);
    const tooltipHeight = 140;

    let top = rect.bottom + 12;
    let arrowDir: 'up' | 'down' = 'up';

    if (top + tooltipHeight > window.innerHeight - 20) {
      top = rect.top - tooltipHeight - 12;
      arrowDir = 'down';
    }

    let left = rect.left + rect.width / 2 - tooltipWidth / 2;
    left = Math.max(16, Math.min(left, window.innerWidth - tooltipWidth - 16));

    setTooltipPos({ top, left, arrowDir });
  }, [step]);

  useEffect(() => {
    if (!visible || !step) return;
    positionTooltip();

    const el = document.getElementById(step.targetId);
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'center' });
      setTimeout(positionTooltip, 400);
    }

    window.addEventListener('resize', positionTooltip);
    return () => window.removeEventListener('resize', positionTooltip);
  }, [visible, currentStep, step, positionTooltip]);

  function handleDismiss() {
    setVisible(false);
    markOnboardingSeen().catch(() => {
      // best effort
    });
  }

  function handleNext() {
    if (currentStep < steps.length - 1) {
      setCurrentStep(currentStep + 1);
    } else {
      handleDismiss();
    }
  }

  if (!visible || !step) return null;

  const targetEl = typeof document !== 'undefined' ? document.getElementById(step.targetId) : null;
  const targetRect = targetEl?.getBoundingClientRect();

  return (
    <>
      {/* Backdrop overlay */}
      <div className="fixed inset-0 z-[9998]" onClick={handleDismiss}>
        <svg className="w-full h-full" xmlns="http://www.w3.org/2000/svg">
          <defs>
            <mask id="onboarding-mask">
              <rect x="0" y="0" width="100%" height="100%" fill="white" />
              {targetRect && (
                <rect
                  x={targetRect.left - 4}
                  y={targetRect.top - 4}
                  width={targetRect.width + 8}
                  height={targetRect.height + 8}
                  rx="8"
                  fill="black"
                />
              )}
            </mask>
          </defs>
          <rect
            x="0"
            y="0"
            width="100%"
            height="100%"
            fill="rgba(0,0,0,0.5)"
            mask="url(#onboarding-mask)"
          />
        </svg>
      </div>

      {/* Highlight ring around target */}
      {targetRect && (
        <div
          className="fixed z-[9999] pointer-events-none rounded-lg ring-2 ring-brand-500 ring-offset-2"
          style={{
            top: targetRect.top - 4,
            left: targetRect.left - 4,
            width: targetRect.width + 8,
            height: targetRect.height + 8,
          }}
        />
      )}

      {/* Tooltip */}
      <div
        className="fixed z-[10000] w-[320px] max-w-[calc(100vw-32px)] bg-white rounded-xl border border-gray-200 shadow-xl p-5"
        style={{ top: tooltipPos.top, left: tooltipPos.left }}
        onClick={(e) => e.stopPropagation()}
      >
        {/* Progress dots */}
        <div className="flex gap-1.5 mb-3">
          {steps.map((_, i) => (
            <div
              key={i}
              className={`h-1 rounded-full transition-all ${
                i === currentStep ? 'w-4 bg-brand-600' : i < currentStep ? 'w-2 bg-brand-300' : 'w-2 bg-gray-200'
              }`}
            />
          ))}
        </div>

        <h3 className="text-sm font-semibold text-gray-900 mb-1">{step.title}</h3>
        <p className="text-xs text-gray-500 leading-relaxed mb-4">{step.description}</p>

        <div className="flex items-center justify-between">
          <button
            onClick={handleDismiss}
            className="text-xs text-gray-400 hover:text-gray-600 transition-colors"
          >
            Skip
          </button>
          <button
            onClick={handleNext}
            className="rounded-lg bg-brand-800 px-4 py-2 text-xs font-semibold text-white hover:bg-brand-900 transition-colors"
          >
            {currentStep < steps.length - 1 ? 'Next' : 'Got it!'}
          </button>
        </div>
      </div>
    </>
  );
}
