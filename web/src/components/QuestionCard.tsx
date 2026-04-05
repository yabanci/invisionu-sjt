'use client';
import { useEffect, useRef } from 'react';
import type { Question } from '@/lib/api';

interface Props {
  question: Question;
  rankings: Record<string, number>;
  onChange: (label: string, rank: number) => void;
  total: number;
}

const RANKS = [1, 2, 3, 4];
const RANK_LABELS = ['Most effective', '2nd best', '3rd best', 'Least effective'];

function rankSymbol(r: number): string {
  return ['①', '②', '③', '④'][r - 1] ?? String(r);
}

export function QuestionCard({ question, rankings, onChange, total }: Props) {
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
    <div ref={containerRef} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-5 sm:p-6 flex flex-col gap-5">
      {/* Header */}
      <div className="flex items-center gap-2 flex-wrap">
        <span className="text-sm font-medium text-gray-500">
          Q{question.number}/{total}
        </span>
        <span className="rounded-full bg-brand-50 border border-brand-200 px-2.5 py-0.5 text-xs text-brand-700 font-medium">
          Dim {question.dimension}
        </span>
        <span className="rounded-full bg-gray-100 border border-gray-200 px-2.5 py-0.5 text-xs text-gray-500">
          {question.technique}
        </span>
      </div>

      {/* Question body */}
      <p className="text-gray-900 text-sm sm:text-base leading-relaxed">{question.body}</p>

      {/* Ranking guide */}
      <div className="flex items-center gap-4 text-xs text-gray-400 border-b border-gray-100 pb-3">
        <span>Rank each option:</span>
        <span className="flex items-center gap-1">① Most effective → ④ Least effective</span>
      </div>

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
              className={`rounded-xl border p-4 flex flex-col gap-3 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition-all ${
                selected !== undefined && !isDuplicate
                  ? 'border-brand-200 bg-brand-50/50'
                  : isDuplicate
                    ? 'border-red-200 bg-red-50/50'
                    : 'border-gray-200 bg-gray-50 hover:border-gray-300'
              }`}
            >
              <div className="flex items-start gap-3">
                <span className="font-mono text-brand-700 font-bold text-sm mt-0.5">{opt.label}</span>
                <span className="text-gray-700 text-sm leading-relaxed">{opt.text}</span>
              </div>
              <div className="flex gap-2">
                {RANKS.map((rank) => {
                  const isSelected = selected === rank;
                  return (
                    <button
                      key={rank}
                      onClick={() => onChange(opt.label, rank)}
                      title={RANK_LABELS[rank - 1]}
                      className={`w-9 h-9 rounded-lg text-sm font-semibold transition-all
                        ${isSelected && !isDuplicate ? 'bg-brand-800 text-white shadow-sm scale-105' : ''}
                        ${isSelected && isDuplicate ? 'bg-red-500 text-white shadow-sm scale-105' : ''}
                        ${!isSelected ? 'bg-white border border-gray-200 text-gray-400 hover:border-brand-300 hover:text-brand-600 active:scale-95' : ''}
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

      {/* Keyboard hint - desktop only */}
      <div className="hidden sm:flex items-center gap-1.5 text-xs text-gray-300">
        <kbd className="px-1.5 py-0.5 rounded bg-gray-100 border border-gray-200 text-gray-400 font-mono text-[10px]">Tab</kbd>
        <span>to navigate</span>
        <kbd className="px-1.5 py-0.5 rounded bg-gray-100 border border-gray-200 text-gray-400 font-mono text-[10px]">1-4</kbd>
        <span>to rank</span>
      </div>
    </div>
  );
}
