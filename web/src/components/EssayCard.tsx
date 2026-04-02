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
  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <div className="text-xs font-semibold text-indigo-400 uppercase tracking-wider">
          Essay {current}/{total}
        </div>
        <p className="text-lg text-gray-100 leading-relaxed">{question.body}</p>
      </div>

      <textarea
        className="w-full h-48 rounded-lg bg-gray-900 border border-gray-700 px-4 py-3 text-white placeholder-gray-600 focus:outline-none focus:border-indigo-500 resize-y"
        placeholder="Type your response here..."
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />

      <div className="text-xs text-gray-500 text-right">
        {value.length} characters
      </div>
    </div>
  );
}
