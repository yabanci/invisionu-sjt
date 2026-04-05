'use client';
import { useEffect, useState, useMemo, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { Header } from '@/components/Header';
import { OnboardingTour } from '@/components/OnboardingTour';
import { getCandidates, updateCandidateStatus, getPreferences, setBlindMode } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Candidate, CandidateStatusType } from '@/lib/api';

function ScoreSquares({ scores }: { scores?: Record<string, number> }) {
  return (
    <div className="flex gap-0.5">
      {Array.from({ length: 10 }, (_, i) => {
        const score = scores?.[String(i + 1)];
        const color =
          score === undefined
            ? 'bg-gray-200'
            : score >= 75
              ? 'bg-brand-500'
              : score >= 50
                ? 'bg-amber-400'
                : 'bg-red-400';
        return (
          <div
            key={i}
            title={`Dim ${i + 1}: ${score ?? 'N/A'}`}
            className={`w-3.5 h-3.5 rounded-sm ${color} transition-colors`}
          />
        );
      })}
    </div>
  );
}

function FrictionDot({ score }: { score?: number }) {
  if (score === undefined) return null;
  const color = score > 0.6 ? 'bg-red-500' : score > 0.3 ? 'bg-amber-500' : 'bg-brand-500';
  const label = score > 0.6 ? 'High disadvantage' : score > 0.3 ? 'Moderate' : 'Low';
  return (
    <span title={`Friction: ${score.toFixed(2)} — ${label}`} className={`w-2.5 h-2.5 rounded-full ${color} shrink-0`} />
  );
}

const STATUS_COLORS: Record<string, string> = {
  pending: 'bg-gray-100 text-gray-600',
  shortlisted: 'bg-green-50 text-green-700 border border-green-200',
  waitlisted: 'bg-amber-50 text-amber-700 border border-amber-200',
  rejected: 'bg-red-50 text-red-700 border border-red-200',
};

function StatusBadge({ status }: { status?: CandidateStatusType }) {
  const s = status ?? 'pending';
  return (
    <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${STATUS_COLORS[s] ?? STATUS_COLORS.pending}`}>
      {s.charAt(0).toUpperCase() + s.slice(1)}
    </span>
  );
}

function EmptyState() {
  return (
    <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-12 text-center">
      <div className="w-12 h-12 rounded-full bg-gray-100 flex items-center justify-center mx-auto mb-4">
        <svg className="w-6 h-6 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
          <path strokeLinecap="round" strokeLinejoin="round" d="M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z" />
        </svg>
      </div>
      <div className="text-gray-500 text-sm">No candidates yet. Generate invite tokens to get started.</div>
    </div>
  );
}

function computeAiScore(c: Candidate): number {
  const dimScores = Object.values(c.dimension_scores ?? {});
  const dimAvg = dimScores.length > 0 ? dimScores.reduce((a, b) => a + b, 0) / dimScores.length : 0;
  return Math.round(dimAvg * 0.6 + (c.consistency_score ?? 0) * 0.25 + (c.friction_score && c.friction_score > 0.5 ? 15 : 0));
}

function AiScoreBadge({ score }: { score: number }) {
  const color = score >= 70 ? 'bg-green-100 text-green-700' : score >= 50 ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700';
  return (
    <span className={`text-xs font-bold px-2 py-0.5 rounded-full ${color}`}>{score}</span>
  );
}

type SortKey = 'name' | 'date' | 'score' | 'friction' | 'ai_score';
type FilterStatus = 'all' | 'completed' | 'pending';
type CandidateFilterStatus = 'all' | CandidateStatusType;

export default function DashboardPage() {
  const t = useTranslations('dashboard');
  const router = useRouter();
  const { user, _hasHydrated } = useAuthStore();

  const [candidates, setCandidates] = useState<Candidate[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [filterStatus, setFilterStatus] = useState<FilterStatus>('all');
  const [candidateStatusFilter, setCandidateStatusFilter] = useState<CandidateFilterStatus>('all');
  const [sortBy, setSortBy] = useState<SortKey>('ai_score');
  const [sortDesc, setSortDesc] = useState(true);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [blindMode, setBlindModeState] = useState(true);

  const handleToggleBlindMode = useCallback(async () => {
    const next = !blindMode;
    setBlindModeState(next);
    try {
      await setBlindMode(next);
    } catch {
      setBlindModeState(!next);
    }
  }, [blindMode]);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (user.role !== 'committee' && user.role !== 'admin') {
      router.push('/');
      return;
    }
    Promise.all([
      getCandidates(),
      getPreferences().catch(() => null),
    ]).then(([cands]) => {
      setCandidates(cands);
      // Blind mode stays ON by default — committee must explicitly reveal
    }).catch(() => {}).finally(() => setLoading(false));
  }, [_hasHydrated, user, router]);

  const filtered = useMemo(() => {
    let list = [...candidates];

    // Search
    if (search.trim()) {
      const q = search.toLowerCase();
      list = list.filter(
        (c) =>
          (c.name ?? '').toLowerCase().includes(q) ||
          (c.email ?? '').toLowerCase().includes(q),
      );
    }

    // Filter by completion
    if (filterStatus === 'completed') {
      list = list.filter((c) => c.completed_at);
    } else if (filterStatus === 'pending') {
      list = list.filter((c) => !c.completed_at);
    }

    // Filter by candidate status
    if (candidateStatusFilter !== 'all') {
      list = list.filter((c) => (c.candidate_status ?? 'pending') === candidateStatusFilter);
    }

    // Sort
    list.sort((a, b) => {
      let cmp = 0;
      switch (sortBy) {
        case 'name':
          cmp = (a.name ?? '').localeCompare(b.name ?? '');
          break;
        case 'date':
          cmp = (a.completed_at ?? '').localeCompare(b.completed_at ?? '');
          break;
        case 'score':
          cmp = (a.consistency_score ?? 0) - (b.consistency_score ?? 0);
          break;
        case 'friction':
          cmp = (a.friction_score ?? 0) - (b.friction_score ?? 0);
          break;
        case 'ai_score':
          cmp = computeAiScore(a) - computeAiScore(b);
          break;
      }
      return sortDesc ? -cmp : cmp;
    });

    return list;
  }, [candidates, search, filterStatus, candidateStatusFilter, sortBy, sortDesc]);

  const completedCount = candidates.filter((c) => c.completed_at).length;
  const pendingCount = candidates.length - completedCount;

  function toggleSelect(id: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else if (next.size < 3) {
        next.add(id);
      }
      return next;
    });
  }

  function toggleSort(key: SortKey) {
    if (sortBy === key) {
      setSortDesc(!sortDesc);
    } else {
      setSortBy(key);
      setSortDesc(true);
    }
  }

  function SortIcon({ field }: { field: SortKey }) {
    if (sortBy !== field) return null;
    return (
      <svg className={`w-3 h-3 inline ml-1 transition-transform ${sortDesc ? '' : 'rotate-180'}`} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
        <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
      </svg>
    );
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-8">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-48" />
            <div className="flex gap-3">
              <div className="h-10 bg-gray-200 rounded-xl flex-1" />
              <div className="h-10 bg-gray-200 rounded-xl w-32" />
            </div>
            <div className="h-64 bg-gray-200 rounded-2xl" />
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="max-w-6xl mx-auto px-4 sm:px-6 py-6 sm:py-8">
        {/* Blind mode banner */}
        {blindMode && (
          <div className="mb-4 px-4 py-2.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between text-sm text-amber-700 font-medium">
            <div className="flex items-center gap-2">
              <svg className="w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.878 9.878L3 3m6.878 6.878L21 21" />
              </svg>
              Blind Review Mode Active
            </div>
            <button
              onClick={handleToggleBlindMode}
              className="px-3 py-1 rounded-lg bg-amber-200 text-amber-800 text-xs font-semibold hover:bg-amber-300 transition-colors"
            >
              Reveal Identities
            </button>
          </div>
        )}

        {/* Header row */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
          <div>
            <h1 className="text-2xl font-bold text-gray-900" id="dashboard-title">{t('title')}</h1>
            <p className="text-sm text-gray-400 mt-0.5">
              {candidates.length} total &middot; {completedCount} completed &middot; {pendingCount} pending
            </p>
          </div>
          <div className="flex items-center gap-3">
            <Link
              href="/dashboard/report"
              className="px-4 py-2.5 rounded-xl bg-white border border-gray-200 text-sm text-gray-600 hover:bg-gray-50 transition-colors font-medium shadow-sm"
            >
              Generate Report
            </Link>
            <button
              onClick={handleToggleBlindMode}
              title={blindMode ? 'Disable blind mode' : 'Enable blind mode'}
              className={`p-2.5 rounded-xl border transition-colors shadow-sm ${
                blindMode
                  ? 'bg-amber-50 border-amber-200 text-amber-700 hover:bg-amber-100'
                  : 'bg-white border-gray-200 text-gray-500 hover:bg-gray-50'
              }`}
            >
              {blindMode ? (
                <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.878 9.878L3 3m6.878 6.878L21 21" />
                </svg>
              ) : (
                <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M2.036 12.322a1.012 1.012 0 010-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178z" />
                  <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
              )}
            </button>
          </div>
        </div>

        {/* Search & Filter */}
        <div className="flex flex-col sm:flex-row gap-3 mb-6" id="dashboard-filters">
          <div className="relative flex-1">
            <svg className="w-4 h-4 text-gray-400 absolute left-3.5 top-1/2 -translate-y-1/2" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
            <input
              type="text"
              placeholder="Search by name or email..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="w-full rounded-xl bg-white border border-gray-200 pl-10 pr-4 py-2.5 text-sm text-gray-900 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent transition"
            />
          </div>
          <div className="flex gap-2 flex-wrap">
            {(['all', 'completed', 'pending'] as const).map((status) => (
              <button
                key={status}
                onClick={() => setFilterStatus(status)}
                className={`px-4 py-2.5 rounded-xl text-sm font-medium transition-all ${
                  filterStatus === status
                    ? 'bg-brand-800 text-white shadow-sm'
                    : 'bg-white border border-gray-200 text-gray-600 hover:bg-gray-50'
                }`}
              >
                {status === 'all' ? 'All' : status === 'completed' ? 'Completed' : 'Pending'}
              </button>
            ))}
            <div className="w-px h-8 bg-gray-200 self-center mx-1 hidden sm:block" />
            {(['all', 'shortlisted', 'waitlisted', 'rejected', 'pending'] as CandidateFilterStatus[]).map((s) => (
              <button
                key={`cs-${s}`}
                onClick={() => setCandidateStatusFilter(s)}
                className={`px-3 py-2.5 rounded-xl text-xs font-medium transition-all ${
                  candidateStatusFilter === s
                    ? 'bg-brand-800 text-white shadow-sm'
                    : 'bg-white border border-gray-200 text-gray-600 hover:bg-gray-50'
                }`}
              >
                {s === 'all' ? 'Any Status' : s.charAt(0).toUpperCase() + s.slice(1)}
              </button>
            ))}
          </div>

          {/* Sort control */}
          <div className="flex items-center gap-2">
            <span className="text-xs text-gray-400">Sort:</span>
            <select
              value={sortBy}
              onChange={(e) => { setSortBy(e.target.value as SortKey); setSortDesc(true); }}
              className="rounded-lg bg-white border border-gray-200 px-3 py-2 text-sm text-gray-700 focus:outline-none focus:ring-2 focus:ring-brand-500"
            >
              <option value="ai_score">AI Score</option>
              <option value="name">Name</option>
              <option value="date">Date</option>
              <option value="score">Consistency</option>
              <option value="friction">Friction</option>
            </select>
            <button
              onClick={() => setSortDesc(!sortDesc)}
              className="p-2 rounded-lg bg-white border border-gray-200 text-gray-500 hover:bg-gray-50 text-xs"
            >
              {sortDesc ? '↓' : '↑'}
            </button>
          </div>
        </div>

        {candidates.length === 0 ? (
          <EmptyState />
        ) : filtered.length === 0 ? (
          <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-12 text-center">
            <div className="text-gray-400 text-sm">No candidates match your search.</div>
          </div>
        ) : (
          <>
            {/* Desktop table */}
            <div id="dashboard-candidates" className="hidden md:block bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-gray-100">
                    <th className="pl-6 pr-2 py-4 w-8">
                      <span className="sr-only">Select</span>
                    </th>
                    <th className="px-4 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider cursor-pointer select-none hover:text-gray-600" onClick={() => toggleSort('name')}>
                      Candidate <SortIcon field="name" />
                    </th>
                    <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider cursor-pointer select-none hover:text-gray-600" onClick={() => toggleSort('date')}>
                      Completed <SortIcon field="date" />
                    </th>
                    <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider cursor-pointer select-none hover:text-gray-600" onClick={() => toggleSort('score')}>
                      Score <SortIcon field="score" />
                    </th>
                    <th className="px-4 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider cursor-pointer select-none hover:text-gray-600" onClick={() => toggleSort('ai_score')}>
                      AI Score <SortIcon field="ai_score" />
                    </th>
                    {!blindMode && (
                    <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider cursor-pointer select-none hover:text-gray-600" onClick={() => toggleSort('friction')}>
                      Context <SortIcon field="friction" />
                    </th>
                    )}
                    <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">
                      Dimensions
                    </th>
                    <th className="px-6 py-4" />
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-100">
                  {filtered.map((c) => (
                    <tr key={c.id} className="hover:bg-gray-50/50 transition-colors cursor-pointer" onClick={(e) => { if ((e.target as HTMLElement).tagName !== 'INPUT') router.push(`/dashboard/${c.id}`); }}>
                      <td className="pl-6 pr-2 py-4 w-8">
                        <input
                          type="checkbox"
                          checked={selected.has(c.id)}
                          onChange={() => toggleSelect(c.id)}
                          disabled={!selected.has(c.id) && selected.size >= 3}
                          className="w-4 h-4 rounded border-gray-300 text-brand-600 focus:ring-brand-500 disabled:opacity-30 cursor-pointer"
                        />
                      </td>
                      <td className="px-4 py-4">
                        <div className="flex items-center gap-3">
                          {!blindMode && <FrictionDot score={c.friction_score} />}
                          <div>
                            <div className="flex items-center gap-2">
                              <span className="font-medium text-gray-900 text-sm">
                                {blindMode ? `Candidate #${filtered.indexOf(c) + 1}` : (c.name ?? '—')}
                              </span>
                              <StatusBadge status={c.candidate_status} />
                            </div>
                            {!blindMode && (
                              <div className="text-xs text-gray-400">{c.email ?? c.id.slice(0, 8)}</div>
                            )}
                          </div>
                        </div>
                      </td>
                      <td className="px-6 py-4 text-sm text-gray-500">
                        {c.completed_at ? (
                          <span>{new Date(c.completed_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}</span>
                        ) : (
                          <span className="text-xs text-gray-300 bg-gray-100 px-2 py-0.5 rounded-full">Pending</span>
                        )}
                      </td>
                      <td className="px-6 py-4 text-sm font-medium text-gray-700">
                        {c.consistency_score !== undefined ? `${c.consistency_score}%` : '—'}
                      </td>
                      <td className="px-4 py-4">
                        {c.dimension_scores ? <AiScoreBadge score={computeAiScore(c)} /> : <span className="text-gray-300">—</span>}
                      </td>
                      {!blindMode && (
                      <td className="px-6 py-4">
                        {c.friction_score !== undefined ? (
                          <div className="flex items-center gap-2">
                            <div className="w-16 h-1.5 rounded-full bg-gray-100">
                              <div
                                className="h-full rounded-full transition-all"
                                style={{
                                  width: `${c.friction_score * 100}%`,
                                  backgroundColor: c.friction_score > 0.6 ? '#ef4444' : c.friction_score > 0.3 ? '#f59e0b' : '#22c55e',
                                }}
                              />
                            </div>
                            <span className="text-xs text-gray-400 font-mono">{c.friction_score.toFixed(2)}</span>
                          </div>
                        ) : (
                          <span className="text-gray-300">—</span>
                        )}
                      </td>
                      )}
                      <td className="px-6 py-4">
                        <ScoreSquares scores={c.dimension_scores} />
                      </td>
                      <td className="px-6 py-4 text-right">
                        <svg className="w-4 h-4 text-gray-300 ml-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                          <path strokeLinecap="round" strokeLinejoin="round" d="M9 5l7 7-7 7" />
                        </svg>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Mobile cards */}
            <div className="md:hidden space-y-3">
              {filtered.map((c) => (
                <div key={c.id} className="bg-white rounded-xl shadow-sm border border-gray-200 p-4 hover:shadow-md transition-shadow">
                  <div className="flex items-start justify-between mb-3">
                    <div className="flex items-center gap-2">
                      <input
                        type="checkbox"
                        checked={selected.has(c.id)}
                        onChange={() => toggleSelect(c.id)}
                        disabled={!selected.has(c.id) && selected.size >= 3}
                        className="w-4 h-4 rounded border-gray-300 text-brand-600 focus:ring-brand-500 disabled:opacity-30 cursor-pointer shrink-0"
                      />
                      {!blindMode && <FrictionDot score={c.friction_score} />}
                      <div>
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className="font-medium text-gray-900 text-sm">
                            {blindMode ? `Candidate #${filtered.indexOf(c) + 1}` : (c.name ?? '—')}
                          </span>
                          <StatusBadge status={c.candidate_status} />
                        </div>
                        {!blindMode && (
                          <div className="text-xs text-gray-400">{c.email ?? c.id.slice(0, 8)}</div>
                        )}
                      </div>
                    </div>
                    {c.completed_at ? (
                      <span className="text-xs text-brand-700 bg-brand-50 px-2 py-0.5 rounded-full font-medium">Done</span>
                    ) : (
                      <span className="text-xs text-gray-400 bg-gray-100 px-2 py-0.5 rounded-full">Pending</span>
                    )}
                  </div>
                  <Link href={`/dashboard/${c.id}`} className="block">
                    <div className="flex items-center justify-between">
                      <ScoreSquares scores={c.dimension_scores} />
                      <div className="flex items-center gap-2">
                        {c.dimension_scores && <AiScoreBadge score={computeAiScore(c)} />}
                        {c.consistency_score !== undefined && (
                          <span className="text-sm font-medium text-gray-700">{c.consistency_score}%</span>
                        )}
                      </div>
                    </div>
                  </Link>
                </div>
              ))}
            </div>
          </>
        )}
      </div>

      {selected.size >= 2 && (
        <div id="dashboard-compare" className="fixed bottom-6 left-1/2 -translate-x-1/2 z-20">
          <button
            onClick={() => router.push(`/dashboard/compare?ids=${Array.from(selected).join(',')}`)}
            className="px-6 py-3 rounded-xl bg-brand-800 text-white text-sm font-semibold hover:bg-brand-900 transition-colors shadow-lg flex items-center gap-2"
          >
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
            </svg>
            Compare Selected ({selected.size})
          </button>
        </div>
      )}

      <OnboardingTour role="committee" />
    </div>
  );
}
