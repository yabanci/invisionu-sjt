'use client';
import type { EssayQuestion } from '@/lib/api';

interface Props {
  question: EssayQuestion;
  value: string;
  onChange: (value: string) => void;
  current: number;
  total: number;
}

export function EssayCard({ question, value, onChange, current, total }: Props) {
  const wordCount = value.trim().split(/\s+/).filter(Boolean).length;

  return (
    <div className="space-y-5">
      <div className="space-y-3">
        <div className="flex items-center gap-2">
          <span className="text-xs font-semibold text-brand-700 bg-brand-50 border border-brand-200 px-2.5 py-0.5 rounded-full uppercase tracking-wider">
            Essay {current}/{total}
          </span>
          {question.dimension && (
            <span className="text-xs text-gray-400 bg-gray-100 px-2 py-0.5 rounded-full">
              Dim {question.dimension}
            </span>
          )}
        </div>
        <p className="text-lg text-gray-900 leading-relaxed">{question.body}</p>
      </div>

      <div className="relative">
        <textarea
          className="w-full min-h-[240px] rounded-xl bg-white border border-gray-200 px-5 py-4 text-gray-900 text-sm leading-relaxed placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent resize-y transition shadow-sm"
          placeholder="Share your thoughts, experiences, and reasoning..."
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      </div>

      <div className="flex items-center justify-between text-xs px-1">
        <div className="flex items-center gap-3">
          <span className={`font-medium ${wordCount >= 100 ? 'text-brand-600' : wordCount >= 50 ? 'text-amber-500' : 'text-gray-400'}`}>
            {wordCount} words
          </span>
          {wordCount > 0 && wordCount < 50 && (
            <span className="text-gray-400">Min recommended: 100 words</span>
          )}
        </div>
        <span className="text-gray-300">{value.length} chars</span>
      </div>
    </div>
  );
}
