'use client';
import { useEffect, useRef } from 'react';
import type { Question } from '@/lib/api';

interface Props {
  question: Question;
  locale: string;
  rankings: Record<string, number>;
  onChange: (label: string, rank: number) => void;
  total: number;
}

const RANKS = [1, 2, 3, 4];

function getBody(q: Question, locale: string): string {
  if (locale === 'en') return q.body_en;
  if (locale === 'kk') return q.body_kk;
  return q.body_ru;
}

function getOptionText(opt: Question['options'][0], locale: string): string {
  if (locale === 'en') return opt.text_en;
  if (locale === 'kk') return opt.text_kk;
  return opt.text_ru;
}

function rankSymbol(r: number): string {
  return ['①', '②', '③', '④'][r - 1] ?? String(r);
}

export function QuestionCard({ question, locale, rankings, onChange, total }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);

  const usedRanks = Object.values(rankings);
  const duplicates = usedRanks.filter((v, i, arr) => arr.indexOf(v) !== i);

  // Keyboard: 1-4 sets rank for focused option
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      const rank = parseInt(e.key);
      if (rank < 1 || rank > 4) return;
      const el = document.activeElement as HTMLElement | null;
      if (!el) return;
      const label = el.dataset['optionLabel'];
      if (label) onChange(label, rank);
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onChange]);

  return (
    <div ref={containerRef} className="rounded-xl border border-gray-800 bg-gray-900 p-6 flex flex-col gap-6">
      {/* Header */}
      <div className="flex items-center gap-3 flex-wrap">
        <span className="text-sm text-gray-500">
          {question.number}/{total}
        </span>
        <span className="rounded-full bg-indigo-900/50 border border-indigo-700 px-3 py-0.5 text-xs text-indigo-300">
          Dim {question.dimension}
        </span>
        <span className="rounded-full bg-gray-800 border border-gray-700 px-3 py-0.5 text-xs text-gray-400">
          {question.technique}
        </span>
      </div>

      {/* Question body */}
      <p className="text-white text-base leading-relaxed">{getBody(question, locale)}</p>

      {/* Options */}
      <div className="flex flex-col gap-3">
        {question.options.map((opt) => {
          const selected = rankings[opt.label];
          const isDuplicate = selected !== undefined && duplicates.includes(selected);

          return (
            <div
              key={opt.label}
              tabIndex={0}
              data-option-label={opt.label}
              className="rounded-lg border border-gray-700 bg-gray-800 p-4 flex flex-col gap-3 focus:outline-none focus:border-indigo-500"
            >
              <div className="flex items-start gap-3">
                <span className="font-mono text-indigo-400 font-bold">{opt.label}</span>
                <span className="text-gray-300 text-sm leading-relaxed">{getOptionText(opt, locale)}</span>
              </div>
              <div className="flex gap-2">
                {RANKS.map((rank) => {
                  const isSelected = selected === rank;
                  return (
                    <button
                      key={rank}
                      onClick={() => onChange(opt.label, rank)}
                      className={`w-9 h-9 rounded-lg text-sm font-semibold transition-colors
                        ${isSelected && !isDuplicate ? 'bg-indigo-600 text-white' : ''}
                        ${isSelected && isDuplicate ? 'bg-red-600 text-white' : ''}
                        ${!isSelected ? 'bg-gray-700 text-gray-400 hover:bg-gray-600' : ''}
                      `}
                    >
                      {rankSymbol(rank)}
                    </button>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
