'use client';
import { useEffect, useState, useRef, useCallback } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { Header } from '@/components/Header';
import { useAuthStore } from '@/store/auth';
import {
  startInterview,
  sendInterviewMessage,
  type InterviewSession,
  type InterviewMessage,
} from '@/lib/api';

const MAX_ROUNDS = 5;
const MAX_MESSAGES = MAX_ROUNDS * 2;

const DIMENSION_LABELS: Record<number, string> = {
  1: 'Vision',
  2: 'Integrity',
  3: 'Resilience',
  4: 'Empathy',
  5: 'Collaboration',
  6: 'Initiative',
  7: 'Communication',
  8: 'Adaptability',
  9: 'Accountability',
  10: 'Growth',
};

function TimeAgo({ date }: { date: string }) {
  const d = new Date(date);
  const now = new Date();
  const diff = Math.floor((now.getTime() - d.getTime()) / 1000);
  if (diff < 60) return <span>just now</span>;
  if (diff < 3600) return <span>{Math.floor(diff / 60)}m ago</span>;
  return <span>{d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</span>;
}

function MessageBubble({ msg }: { msg: InterviewMessage }) {
  const isInterviewer = msg.role === 'interviewer';

  return (
    <div className={`flex gap-3 ${isInterviewer ? 'justify-start' : 'justify-end'}`}>
      {isInterviewer && (
        <div className="w-8 h-8 rounded-full bg-brand-600 text-white flex items-center justify-center text-xs font-bold shrink-0 mt-1">
          AI
        </div>
      )}
      <div className={`max-w-[80%] sm:max-w-[70%]`}>
        {isInterviewer && msg.dimension && (
          <span className="inline-block text-[10px] font-medium text-brand-600 bg-brand-50 border border-brand-100 rounded-full px-2 py-0.5 mb-1">
            {DIMENSION_LABELS[msg.dimension] ?? `Dim ${msg.dimension}`}
          </span>
        )}
        <div
          className={`rounded-2xl px-4 py-3 text-sm leading-relaxed ${
            isInterviewer
              ? 'bg-white border border-gray-200 text-gray-900 rounded-tl-md'
              : 'bg-brand-800 text-white rounded-tr-md'
          }`}
        >
          {msg.content}
        </div>
        <div className={`text-[10px] text-gray-400 mt-1 ${isInterviewer ? '' : 'text-right'}`}>
          <TimeAgo date={msg.created_at} />
        </div>
      </div>
      {!isInterviewer && (
        <div className="w-8 h-8 rounded-full bg-gray-200 text-gray-600 flex items-center justify-center text-xs font-bold shrink-0 mt-1">
          You
        </div>
      )}
    </div>
  );
}

export default function InterviewPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const attemptId = searchParams.get('attempt');
  const { user, _hasHydrated } = useAuthStore();

  const [session, setSession] = useState<InterviewSession | null>(null);
  const [messages, setMessages] = useState<InterviewMessage[]>([]);
  const [input, setInput] = useState('');
  const [sending, setSending] = useState(false);
  const [completed, setCompleted] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const messagesEndRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const scrollToBottom = useCallback(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, []);

  useEffect(() => {
    scrollToBottom();
  }, [messages, scrollToBottom]);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (!attemptId) {
      setError('Missing attempt parameter');
      setLoading(false);
      return;
    }

    startInterview(attemptId)
      .then((res) => {
        setSession(res.session);
        setMessages([res.message]);
        if (res.session.status === 'completed') {
          setCompleted(true);
        }
      })
      .catch(() => {
        setError('Failed to start interview session');
      })
      .finally(() => setLoading(false));
  }, [_hasHydrated, user, attemptId, router]);

  async function handleSend() {
    if (!session || !input.trim() || sending || completed) return;
    if (messages.length >= MAX_MESSAGES) return;

    const content = input.trim();
    setInput('');
    setSending(true);

    try {
      const res = await sendInterviewMessage(session.id, content);
      setMessages((prev) => {
        const next = [...prev, res.candidate_message];
        if (res.ai_message) next.push(res.ai_message);
        return next;
      });
      if (res.session_completed) {
        setCompleted(true);
      }
    } catch {
      setError('Failed to send message. Please try again.');
    } finally {
      setSending(false);
      textareaRef.current?.focus();
    }
  }

  function handleKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  }

  const candidateMessageCount = messages.filter((m) => m.role === 'candidate').length;
  const roundsUsed = candidateMessageCount;
  const canSend = !completed && !sending && roundsUsed < MAX_ROUNDS;

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-12">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-56" />
            <div className="h-64 bg-gray-200 rounded-2xl" />
          </div>
        </div>
      </div>
    );
  }

  if (error && !session) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-3xl mx-auto px-4 sm:px-6 py-12 text-center">
          <div className="bg-white rounded-2xl border border-gray-200 shadow-sm p-8">
            <div className="text-red-500 text-sm mb-4">{error}</div>
            <Link href="/portal" className="text-sm text-brand-700 hover:text-brand-800 font-medium">
              Back to Portal
            </Link>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      <Header />

      <div className="flex-1 flex flex-col max-w-3xl mx-auto w-full px-4 sm:px-6 py-4 sm:py-6">
        {/* Title bar */}
        <div className="flex items-center justify-between mb-4">
          <div>
            <h1 className="text-lg sm:text-xl font-bold text-gray-900">AI Interview Practice</h1>
            <p className="text-xs text-gray-400 mt-0.5">
              Round {Math.min(roundsUsed + 1, MAX_ROUNDS)} of {MAX_ROUNDS}
            </p>
          </div>
          <div className="flex items-center gap-2">
            <div className="flex gap-1">
              {Array.from({ length: MAX_ROUNDS }, (_, i) => (
                <div
                  key={i}
                  className={`w-2 h-2 rounded-full transition-colors ${
                    i < roundsUsed ? 'bg-brand-600' : 'bg-gray-200'
                  }`}
                />
              ))}
            </div>
          </div>
        </div>

        {/* Completed banner */}
        {completed && (
          <div className="bg-brand-50 border border-brand-200 rounded-xl p-4 mb-4 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <svg className="w-5 h-5 text-brand-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span className="text-sm font-semibold text-brand-800">Session Complete</span>
            </div>
            <Link
              href="/portal"
              className="text-sm font-medium text-brand-700 hover:text-brand-800 transition-colors"
            >
              Back to Portal
            </Link>
          </div>
        )}

        {/* Error banner */}
        {error && session && (
          <div className="bg-red-50 border border-red-200 rounded-xl p-3 mb-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {/* Chat messages */}
        <div className="flex-1 overflow-y-auto bg-white rounded-2xl border border-gray-200 shadow-sm p-4 sm:p-6 space-y-4 min-h-[300px] max-h-[60vh]">
          {messages.map((msg) => (
            <MessageBubble key={msg.id} msg={msg} />
          ))}
          {sending && (
            <div className="flex gap-3 justify-start">
              <div className="w-8 h-8 rounded-full bg-brand-600 text-white flex items-center justify-center text-xs font-bold shrink-0">
                AI
              </div>
              <div className="bg-white border border-gray-200 rounded-2xl rounded-tl-md px-4 py-3">
                <div className="flex gap-1">
                  <div className="w-2 h-2 rounded-full bg-gray-300 animate-bounce" style={{ animationDelay: '0ms' }} />
                  <div className="w-2 h-2 rounded-full bg-gray-300 animate-bounce" style={{ animationDelay: '150ms' }} />
                  <div className="w-2 h-2 rounded-full bg-gray-300 animate-bounce" style={{ animationDelay: '300ms' }} />
                </div>
              </div>
            </div>
          )}
          <div ref={messagesEndRef} />
        </div>

        {/* Input area */}
        <div className="mt-4">
          {canSend ? (
            <div className="flex gap-2">
              <textarea
                ref={textareaRef}
                value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={handleKeyDown}
                placeholder="Type your response..."
                rows={2}
                className="flex-1 rounded-xl border border-gray-200 bg-white px-4 py-3 text-sm text-gray-900 placeholder-gray-400 resize-none focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition"
              />
              <button
                onClick={handleSend}
                disabled={!input.trim() || sending}
                className="self-end shrink-0 rounded-xl bg-brand-800 px-5 py-3 text-sm font-semibold text-white hover:bg-brand-900 transition-colors disabled:opacity-40 disabled:cursor-not-allowed shadow-sm"
              >
                <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
                </svg>
              </button>
            </div>
          ) : (
            <div className="text-center text-sm text-gray-400 py-3">
              {completed ? 'This interview session is complete.' : 'You have used all available rounds.'}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
