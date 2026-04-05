'use client';
import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { Header } from '@/components/Header';
import {
  getStats,
  getInvites,
  createInvite,
  deleteInvite,
  exportCSV,
  getCohorts,
  createCohort,
  deleteCohort,
  getAuditLog,
  getAdminQuestions,
  createQuestion,
  toggleQuestion,
  createEssayQuestion,
  getWebhooks,
  createWebhook,
  deleteWebhook,
} from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Invite, Stats, Cohort, AuditEntry, Question, WebhookConfig } from '@/lib/api';

type Tab = 'overview' | 'invites' | 'cohorts' | 'audit' | 'builder' | 'webhooks';

const STATUS_COLORS: Record<string, string> = {
  shortlisted: 'bg-green-100 text-green-700',
  waitlisted: 'bg-yellow-100 text-yellow-700',
  rejected: 'bg-red-100 text-red-700',
  pending: 'bg-gray-100 text-gray-500',
};

const AUDIT_ACTION_COLORS: Record<string, string> = {
  status_change: 'bg-blue-100 text-blue-700',
  export: 'bg-purple-100 text-purple-700',
  login: 'bg-green-100 text-green-700',
  invite_created: 'bg-brand-100 text-brand-700',
  invite_deleted: 'bg-red-100 text-red-700',
  cohort_created: 'bg-teal-100 text-teal-700',
  cohort_deleted: 'bg-orange-100 text-orange-700',
};

const DIMENSION_LABELS: Record<string, string> = {
  '1': 'Leadership',
  '2': 'Teamwork',
  '3': 'Ethics',
  '4': 'Communication',
  '5': 'Problem Solving',
};

function StatCard({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
      <div className="text-sm text-gray-400 mb-1">{label}</div>
      <div className="text-3xl font-bold text-gray-900">{value}</div>
    </div>
  );
}

function TabButton({ active, onClick, children }: { active: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button
      onClick={onClick}
      className={`px-4 py-2.5 rounded-xl text-sm font-medium transition-colors ${
        active
          ? 'bg-brand-800 text-white shadow-sm'
          : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
      }`}
    >
      {children}
    </button>
  );
}

function OverviewTab({ stats }: { stats: Stats | null }) {
  if (!stats) return null;

  const statusBreakdown = stats.status_breakdown ?? {};
  const dimensionAverages = stats.dimension_averages ?? {};
  const maxDimScore = Math.max(...Object.values(dimensionAverages), 1);

  return (
    <div className="flex flex-col gap-6">
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
        <StatCard label="Total Candidates" value={stats.total_candidates ?? 0} />
        <StatCard label="Completed" value={stats.completed ?? 0} />
        <StatCard label="Pending" value={stats.pending ?? 0} />
        <StatCard label="Invites Issued" value={stats.total_invites ?? 0} />
        <StatCard label="Invites Used" value={stats.used_invites ?? 0} />
      </div>

      {Object.keys(statusBreakdown).length > 0 && (
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
          <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">Status Breakdown</h3>
          <div className="flex flex-wrap gap-3">
            {Object.entries(statusBreakdown).map(([status, count]) => (
              <span
                key={status}
                className={`inline-flex items-center gap-2 text-sm font-medium px-4 py-2 rounded-full ${STATUS_COLORS[status] ?? 'bg-gray-100 text-gray-500'}`}
              >
                <span className="capitalize">{status}</span>
                <span className="font-bold">{count}</span>
              </span>
            ))}
          </div>
        </div>
      )}

      {Object.keys(dimensionAverages).length > 0 && (
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
          <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">Dimension Averages</h3>
          <div className="space-y-3">
            {Object.entries(dimensionAverages).map(([dim, score]) => (
              <div key={dim} className="flex items-center gap-3">
                <div className="w-32 sm:w-40 text-sm text-gray-600 shrink-0">
                  {DIMENSION_LABELS[dim] ?? `Dimension ${dim}`}
                </div>
                <div className="flex-1 bg-gray-100 rounded-full h-3 overflow-hidden">
                  <div
                    className="h-full bg-brand-500 rounded-full transition-all duration-500"
                    style={{ width: `${(score / maxDimScore) * 100}%` }}
                  />
                </div>
                <div className="text-sm font-semibold text-gray-900 w-12 text-right">
                  {typeof score === 'number' ? score.toFixed(1) : score}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {stats.automation && (
        <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
          <div className="bg-gradient-to-r from-brand-700 to-brand-500 px-6 py-4 flex items-center justify-between">
            <h3 className="text-sm font-semibold text-white uppercase tracking-wider">Automation Impact</h3>
            <span className="text-4xl font-black text-white">
              {stats.automation.time_saved_percent}
            </span>
          </div>
          <div className="p-6 flex flex-col gap-5">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="rounded-xl bg-gray-50 border border-gray-200 p-4">
                <div className="text-xs text-gray-400 uppercase tracking-wider mb-1">Manual Review</div>
                <div className="text-lg font-bold text-gray-900">
                  {stats.automation.manual_hours_equivalent.toFixed(1)} hours
                </div>
                <div className="text-sm text-gray-500">
                  for {stats.automation.total_processed} candidates (40 min/candidate)
                </div>
              </div>
              <div className="rounded-xl bg-brand-50 border border-brand-200 p-4">
                <div className="text-xs text-brand-700 uppercase tracking-wider mb-1">AI Processing</div>
                <div className="text-lg font-bold text-brand-800">
                  {stats.automation.ai_minutes_total.toFixed(1)} minutes
                </div>
                <div className="text-sm text-gray-500">total processing time</div>
              </div>
            </div>

            <div>
              <div className="flex items-center justify-between text-sm mb-2">
                <span className="text-gray-500">Time saved</span>
                <span className="font-semibold text-green-600">{stats.automation.time_saved_percent}</span>
              </div>
              <div className="h-4 rounded-full bg-gray-100 overflow-hidden">
                <div
                  className="h-full rounded-full bg-gradient-to-r from-green-400 to-emerald-500 transition-all duration-700"
                  style={{ width: stats.automation.time_saved_percent }}
                />
              </div>
            </div>

            <div className="text-sm text-gray-500">
              Average processing time:{' '}
              <span className="font-mono font-semibold text-gray-900">
                {stats.automation.total_processed > 0
                  ? (stats.automation.avg_processing_ms / 1000).toFixed(1)
                  : 0}s
              </span>{' '}
              per candidate
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function InvitesTab({
  invites,
  creating,
  copied,
  onCreateInvite,
  onDelete,
  onCopyToken,
  onExportCSV,
}: {
  invites: Invite[];
  creating: boolean;
  copied: string | null;
  onCreateInvite: () => void;
  onDelete: (id: string) => void;
  onCopyToken: (token: string) => void;
  onExportCSV: () => void;
}) {
  return (
    <div>
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Invites</h2>
        <div className="flex gap-3">
          <button
            onClick={onExportCSV}
            className="px-4 py-2.5 rounded-xl bg-white border border-gray-200 text-sm text-gray-600 hover:bg-gray-50 transition-colors font-medium shadow-sm"
          >
            Export CSV
          </button>
          <button
            onClick={onCreateInvite}
            disabled={creating}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-50 transition-colors shadow-sm"
          >
            {creating ? 'Creating...' : 'Create Invite'}
          </button>
        </div>
      </div>

      <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-gray-100">
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Token</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Created</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider hidden sm:table-cell">Expires</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Status</th>
                <th className="px-6 py-4" />
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {invites.map((inv) => (
                <tr key={inv.id} className="hover:bg-gray-50 transition-colors">
                  <td className="px-6 py-4">
                    <div className="flex items-center gap-2">
                      <code className="text-xs text-gray-600 font-mono bg-gray-50 border border-gray-200 px-2.5 py-1 rounded-lg">
                        {inv.token.slice(0, 16)}...
                      </code>
                      <button
                        onClick={() => onCopyToken(inv.token)}
                        className="text-xs text-brand-700 hover:text-brand-800 font-medium"
                      >
                        {copied === inv.token ? 'Copied' : 'Copy'}
                      </button>
                    </div>
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-500">
                    {new Date(inv.created_at).toLocaleDateString()}
                  </td>
                  <td className="px-6 py-4 text-sm text-gray-500 hidden sm:table-cell">
                    {inv.expires_at ? new Date(inv.expires_at).toLocaleDateString() : '\u2014'}
                  </td>
                  <td className="px-6 py-4">
                    <span className={`inline-flex items-center text-xs font-medium px-2.5 py-1 rounded-full ${inv.used_at ? 'bg-brand-50 text-brand-700' : 'bg-gray-100 text-gray-500'}`}>
                      {inv.used_at ? 'Used' : 'Available'}
                    </span>
                  </td>
                  <td className="px-6 py-4 text-right flex items-center justify-end gap-3">
                    <a
                      href={`${process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1/admin/invites/${inv.id}/qr`}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-sm text-brand-700 hover:text-brand-800 transition-colors font-medium"
                      title="Download QR Code"
                    >
                      QR
                    </a>
                    <button
                      onClick={() => onDelete(inv.id)}
                      className="text-sm text-red-500 hover:text-red-600 transition-colors font-medium"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
              {invites.length === 0 && (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-sm text-gray-400">
                    No invites yet
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

function CohortsTab({
  cohorts,
  onCreateCohort,
  onDeleteCohort,
}: {
  cohorts: Cohort[];
  onCreateCohort: (name: string, description?: string) => Promise<void>;
  onDeleteCohort: (id: string) => Promise<void>;
}) {
  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!name.trim()) return;
    setSubmitting(true);
    try {
      await onCreateCohort(name.trim(), description.trim() || undefined);
      setName('');
      setDescription('');
      setShowForm(false);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Cohorts</h2>
        <button
          onClick={() => setShowForm(!showForm)}
          className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
        >
          {showForm ? 'Cancel' : 'Create Cohort'}
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 mb-4 space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Name</label>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
              placeholder="e.g. Spring 2026"
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Description</label>
            <input
              type="text"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
              placeholder="Optional description"
            />
          </div>
          <button
            type="submit"
            disabled={submitting || !name.trim()}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-50 transition-colors shadow-sm"
          >
            {submitting ? 'Creating...' : 'Create'}
          </button>
        </form>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        {cohorts.map((cohort) => (
          <div key={cohort.id} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-start justify-between">
              <div>
                <h3 className="text-base font-semibold text-gray-900">{cohort.name}</h3>
                {cohort.description && (
                  <p className="text-sm text-gray-500 mt-1">{cohort.description}</p>
                )}
              </div>
              <span className={`shrink-0 ml-3 inline-flex items-center text-xs font-medium px-2.5 py-1 rounded-full ${cohort.active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'}`}>
                {cohort.active ? 'Active' : 'Inactive'}
              </span>
            </div>
            <div className="flex items-center justify-between mt-4 pt-3 border-t border-gray-100">
              <span className="text-xs text-gray-400">
                Created {new Date(cohort.created_at).toLocaleDateString()}
              </span>
              <button
                onClick={() => onDeleteCohort(cohort.id)}
                className="text-sm text-red-500 hover:text-red-600 transition-colors font-medium"
              >
                Delete
              </button>
            </div>
          </div>
        ))}
        {cohorts.length === 0 && (
          <div className="col-span-full bg-white rounded-2xl shadow-sm border border-gray-200 p-12 text-center text-sm text-gray-400">
            No cohorts yet
          </div>
        )}
      </div>
    </div>
  );
}

function AuditLogTab({ entries }: { entries: AuditEntry[] }) {
  return (
    <div>
      <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">Audit Log</h2>
      <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
        {entries.length === 0 ? (
          <div className="p-12 text-center text-sm text-gray-400">No audit entries yet</div>
        ) : (
          <div className="divide-y divide-gray-100">
            {entries.map((entry) => (
              <div key={entry.id} className="px-6 py-4 flex flex-col sm:flex-row sm:items-center gap-2 sm:gap-4 hover:bg-gray-50 transition-colors">
                <div className="flex items-center gap-3 flex-1 min-w-0">
                  <span
                    className={`shrink-0 inline-flex items-center text-xs font-medium px-2.5 py-1 rounded-full ${
                      AUDIT_ACTION_COLORS[entry.action] ?? 'bg-gray-100 text-gray-500'
                    }`}
                  >
                    {entry.action.replace(/_/g, ' ')}
                  </span>
                  <div className="min-w-0">
                    <span className="text-sm font-medium text-gray-900">
                      {entry.actor_name ?? entry.actor_id.slice(0, 8)}
                    </span>
                    {entry.target_type && (
                      <span className="text-sm text-gray-500">
                        {' \u2192 '}
                        {entry.target_type}
                        {entry.target_id ? ` (${entry.target_id.slice(0, 8)})` : ''}
                      </span>
                    )}
                  </div>
                </div>
                <time className="text-xs text-gray-400 shrink-0">
                  {new Date(entry.created_at).toLocaleString()}
                </time>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

const TECHNIQUES = [
  { value: 'FC', label: 'Forced Choice (FC)' },
  { value: 'RS', label: 'Rating Scale (RS)' },
  { value: 'PB', label: 'Pick Best (PB)' },
  { value: 'FR', label: 'Free Response (FR)' },
  { value: 'TF', label: 'True/False (TF)' },
  { value: 'DT', label: 'Decision Tree (DT)' },
];

function BuilderTab({
  questions,
  onToggle,
  onCreate,
  onCreateEssay,
}: {
  questions: Question[];
  onToggle: (id: string, active: boolean) => Promise<void>;
  onCreate: (data: {
    number: number;
    technique: string;
    dimension: number;
    body: string;
    options: { label: string; text: string }[];
  }) => Promise<void>;
  onCreateEssay: (data: { number: number; body: string; dimension: number }) => Promise<void>;
}) {
  const [showForm, setShowForm] = useState(false);
  const [showEssayForm, setShowEssayForm] = useState(false);
  const [body, setBody] = useState('');
  const [dimension, setDimension] = useState(1);
  const [technique, setTechnique] = useState('FC');
  const [options, setOptions] = useState(['', '', '', '']);
  const [essayBody, setEssayBody] = useState('');
  const [essayDim, setEssayDim] = useState(1);
  const [submitting, setSubmitting] = useState(false);
  const [togglingIds, setTogglingIds] = useState<Set<string>>(new Set());
  const [activeMap, setActiveMap] = useState<Record<string, boolean>>({});

  function updateOption(i: number, val: string) {
    setOptions((prev) => {
      const next = [...prev];
      next[i] = val;
      return next;
    });
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!body.trim()) return;
    setSubmitting(true);
    try {
      await onCreate({
        number: questions.length + 1,
        technique,
        dimension,
        body: body.trim(),
        options: options.map((text, i) => ({
          label: String.fromCharCode(65 + i),
          text: text.trim(),
        })),
      });
      setBody('');
      setOptions(['', '', '', '']);
      setShowForm(false);
    } finally {
      setSubmitting(false);
    }
  }

  async function handleEssaySubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!essayBody.trim()) return;
    setSubmitting(true);
    try {
      await onCreateEssay({
        number: questions.length + 1,
        body: essayBody.trim(),
        dimension: essayDim,
      });
      setEssayBody('');
      setShowEssayForm(false);
    } finally {
      setSubmitting(false);
    }
  }

  async function handleToggle(id: string) {
    const currentActive = activeMap[id] ?? true;
    const next = !currentActive;
    setTogglingIds((prev) => new Set(prev).add(id));
    setActiveMap((prev) => ({ ...prev, [id]: next }));
    try {
      await onToggle(id, next);
    } catch {
      setActiveMap((prev) => ({ ...prev, [id]: currentActive }));
    } finally {
      setTogglingIds((prev) => {
        const n = new Set(prev);
        n.delete(id);
        return n;
      });
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Assessment Builder</h2>
        <div className="flex gap-2">
          <button
            onClick={() => { setShowEssayForm(!showEssayForm); setShowForm(false); }}
            className="px-4 py-2.5 rounded-xl bg-white border border-gray-200 text-sm font-medium text-gray-600 hover:bg-gray-50 transition-colors shadow-sm"
          >
            {showEssayForm ? 'Cancel' : 'Add Essay Question'}
          </button>
          <button
            onClick={() => { setShowForm(!showForm); setShowEssayForm(false); }}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
          >
            {showForm ? 'Cancel' : 'Add Question'}
          </button>
        </div>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Question Body</label>
            <textarea
              value={body}
              onChange={(e) => setBody(e.target.value)}
              rows={3}
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent resize-none"
              required
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Dimension (1-10)</label>
              <select
                value={dimension}
                onChange={(e) => setDimension(Number(e.target.value))}
                className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
              >
                {Array.from({ length: 10 }, (_, i) => (
                  <option key={i + 1} value={i + 1}>Dimension {i + 1}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Technique</label>
              <select
                value={technique}
                onChange={(e) => setTechnique(e.target.value)}
                className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
              >
                {TECHNIQUES.map((t) => (
                  <option key={t.value} value={t.value}>{t.label}</option>
                ))}
              </select>
            </div>
          </div>
          <div className="space-y-3">
            <label className="block text-sm font-medium text-gray-700">Options</label>
            {options.map((opt, i) => (
              <div key={i} className="flex items-center gap-3">
                <span className="text-sm font-medium text-gray-500 w-6">{String.fromCharCode(65 + i)}</span>
                <input
                  type="text"
                  value={opt}
                  onChange={(e) => updateOption(i, e.target.value)}
                  placeholder={`Option ${String.fromCharCode(65 + i)}`}
                  className="flex-1 px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
                  required
                />
              </div>
            ))}
          </div>
          <button
            type="submit"
            disabled={submitting}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-50 transition-colors shadow-sm"
          >
            {submitting ? 'Creating...' : 'Create Question'}
          </button>
        </form>
      )}

      {showEssayForm && (
        <form onSubmit={handleEssaySubmit} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Essay Question Body</label>
            <textarea
              value={essayBody}
              onChange={(e) => setEssayBody(e.target.value)}
              rows={3}
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent resize-none"
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Dimension (1-10)</label>
            <select
              value={essayDim}
              onChange={(e) => setEssayDim(Number(e.target.value))}
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
            >
              {Array.from({ length: 10 }, (_, i) => (
                <option key={i + 1} value={i + 1}>Dimension {i + 1}</option>
              ))}
            </select>
          </div>
          <button
            type="submit"
            disabled={submitting}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-50 transition-colors shadow-sm"
          >
            {submitting ? 'Creating...' : 'Create Essay Question'}
          </button>
        </form>
      )}

      <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-gray-100">
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider w-16">#</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Body</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider w-24">Dim</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider w-20">Tech</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider w-20">Active</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {questions.map((q) => (
                <tr key={q.id} className="hover:bg-gray-50 transition-colors">
                  <td className="px-6 py-4 text-sm text-gray-500 font-mono">{q.number}</td>
                  <td className="px-6 py-4 text-sm text-gray-900 max-w-md truncate">{q.body}</td>
                  <td className="px-6 py-4 text-sm text-gray-500">{q.dimension}</td>
                  <td className="px-6 py-4">
                    <span className="text-xs font-medium px-2 py-0.5 rounded-full bg-gray-100 text-gray-600">
                      {q.technique}
                    </span>
                  </td>
                  <td className="px-6 py-4">
                    <button
                      onClick={() => handleToggle(q.id)}
                      disabled={togglingIds.has(q.id)}
                      className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none disabled:opacity-50 ${
                        (activeMap[q.id] ?? true) ? 'bg-brand-600' : 'bg-gray-200'
                      }`}
                    >
                      <span
                        className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                          (activeMap[q.id] ?? true) ? 'translate-x-6' : 'translate-x-1'
                        }`}
                      />
                    </button>
                  </td>
                </tr>
              ))}
              {questions.length === 0 && (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-sm text-gray-400">
                    No questions yet
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

const WEBHOOK_EVENTS = [
  'analysis.completed',
  'status.changed',
  'candidate.registered',
  'attempt.completed',
];

function WebhooksTab({
  webhooks,
  onCreateWebhook,
  onDeleteWebhook,
}: {
  webhooks: WebhookConfig[];
  onCreateWebhook: (url: string, events: string[], secret?: string) => Promise<void>;
  onDeleteWebhook: (id: string) => Promise<void>;
}) {
  const [showForm, setShowForm] = useState(false);
  const [url, setUrl] = useState('');
  const [selectedEvents, setSelectedEvents] = useState<Set<string>>(new Set());
  const [secret, setSecret] = useState('');
  const [submitting, setSubmitting] = useState(false);

  function toggleEvent(event: string) {
    setSelectedEvents((prev) => {
      const next = new Set(prev);
      if (next.has(event)) next.delete(event);
      else next.add(event);
      return next;
    });
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!url.trim() || selectedEvents.size === 0) return;
    setSubmitting(true);
    try {
      await onCreateWebhook(url.trim(), Array.from(selectedEvents), secret.trim() || undefined);
      setUrl('');
      setSelectedEvents(new Set());
      setSecret('');
      setShowForm(false);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">Webhooks</h2>
        <button
          onClick={() => setShowForm(!showForm)}
          className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 transition-colors shadow-sm"
        >
          {showForm ? 'Cancel' : 'Add Webhook'}
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} className="bg-white rounded-2xl shadow-sm border border-gray-200 p-6 space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">URL</label>
            <input
              type="url"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder="https://example.com/webhook"
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">Events</label>
            <div className="flex flex-wrap gap-3">
              {WEBHOOK_EVENTS.map((event) => (
                <label key={event} className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={selectedEvents.has(event)}
                    onChange={() => toggleEvent(event)}
                    className="w-4 h-4 rounded border-gray-300 text-brand-600 focus:ring-brand-500"
                  />
                  <span className="text-sm text-gray-700">{event}</span>
                </label>
              ))}
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Secret (optional)</label>
            <input
              type="text"
              value={secret}
              onChange={(e) => setSecret(e.target.value)}
              placeholder="Webhook signing secret"
              className="w-full px-4 py-2.5 rounded-xl border border-gray-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500 focus:border-transparent"
            />
          </div>
          <button
            type="submit"
            disabled={submitting || selectedEvents.size === 0}
            className="px-4 py-2.5 rounded-xl bg-brand-800 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-50 transition-colors shadow-sm"
          >
            {submitting ? 'Creating...' : 'Create Webhook'}
          </button>
        </form>
      )}

      <div className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-gray-100">
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">URL</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Events</th>
                <th className="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider w-20">Active</th>
                <th className="px-6 py-4" />
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {webhooks.map((wh) => (
                <tr key={wh.id} className="hover:bg-gray-50 transition-colors">
                  <td className="px-6 py-4 text-sm text-gray-900 font-mono max-w-xs truncate">{wh.url}</td>
                  <td className="px-6 py-4">
                    <div className="flex flex-wrap gap-1">
                      {wh.events.map((ev) => (
                        <span key={ev} className="text-xs font-medium px-2 py-0.5 rounded-full bg-brand-50 text-brand-700">
                          {ev}
                        </span>
                      ))}
                    </div>
                  </td>
                  <td className="px-6 py-4">
                    <span className={`inline-flex items-center text-xs font-medium px-2.5 py-1 rounded-full ${wh.active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'}`}>
                      {wh.active ? 'Active' : 'Inactive'}
                    </span>
                  </td>
                  <td className="px-6 py-4 text-right">
                    <button
                      onClick={() => onDeleteWebhook(wh.id)}
                      className="text-sm text-red-500 hover:text-red-600 transition-colors font-medium"
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
              {webhooks.length === 0 && (
                <tr>
                  <td colSpan={4} className="px-6 py-12 text-center text-sm text-gray-400">
                    No webhooks configured
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

export default function AdminPage() {
  const t = useTranslations('admin');
  const router = useRouter();
  const { user, _hasHydrated } = useAuthStore();

  const [tab, setTab] = useState<Tab>('overview');
  const [stats, setStats] = useState<Stats | null>(null);
  const [invites, setInvites] = useState<Invite[]>([]);
  const [cohorts, setCohorts] = useState<Cohort[]>([]);
  const [auditLog, setAuditLog] = useState<AuditEntry[]>([]);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [webhooks, setWebhooks] = useState<WebhookConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [copied, setCopied] = useState<string | null>(null);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push('/login');
      return;
    }
    if (user.role !== 'admin') {
      router.push('/');
      return;
    }

    async function load() {
      const [s, inv, coh, audit, q, wh] = await Promise.all([
        getStats().catch(() => null),
        getInvites().catch(() => []),
        getCohorts().catch(() => []),
        getAuditLog().catch(() => []),
        getAdminQuestions().catch(() => ({ questions: [], total: 0 })),
        getWebhooks().catch(() => []),
      ]);
      setStats(s);
      setInvites(inv);
      setCohorts(coh);
      setAuditLog(audit);
      setQuestions(q.questions);
      setWebhooks(wh);
      setLoading(false);
    }
    load();
  }, [_hasHydrated, user, router]);

  async function handleCreateInvite() {
    setCreating(true);
    try {
      const newInvites = await createInvite(1);
      setInvites((prev) => [...newInvites, ...prev]);
    } finally {
      setCreating(false);
    }
  }

  async function handleDelete(id: string) {
    await deleteInvite(id);
    setInvites((prev) => prev.filter((i) => i.id !== id));
  }

  async function handleExportCSV() {
    const blob = await exportCSV();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `sjt-export-${new Date().toISOString().split('T')[0]}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  }

  async function copyToken(token: string) {
    await navigator.clipboard.writeText(token);
    setCopied(token);
    setTimeout(() => setCopied(null), 2000);
  }

  async function handleCreateCohort(name: string, description?: string) {
    const cohort = await createCohort(name, description);
    setCohorts((prev) => [cohort, ...prev]);
  }

  async function handleDeleteCohort(id: string) {
    await deleteCohort(id);
    setCohorts((prev) => prev.filter((c) => c.id !== id));
  }

  async function handleToggleQuestion(id: string, active: boolean) {
    await toggleQuestion(id, active);
  }

  async function handleCreateQuestion(data: {
    number: number;
    technique: string;
    dimension: number;
    body: string;
    options: { label: string; text: string }[];
  }) {
    const q = await createQuestion(data);
    setQuestions((prev) => [...prev, q]);
  }

  async function handleCreateEssayQuestion(data: { number: number; body: string; dimension: number }) {
    await createEssayQuestion(data);
  }

  async function handleCreateWebhook(url: string, events: string[], secret?: string) {
    const wh = await createWebhook(url, events, secret);
    setWebhooks((prev) => [...prev, wh]);
  }

  async function handleDeleteWebhook(id: string) {
    await deleteWebhook(id);
    setWebhooks((prev) => prev.filter((w) => w.id !== id));
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-50">
        <Header />
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-8">
          <div className="animate-pulse space-y-4">
            <div className="h-8 bg-gray-200 rounded-lg w-48" />
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-4 mt-4">
              <div className="h-24 bg-gray-200 rounded-2xl" />
              <div className="h-24 bg-gray-200 rounded-2xl" />
              <div className="h-24 bg-gray-200 rounded-2xl" />
            </div>
            <div className="h-64 bg-gray-200 rounded-2xl mt-4" />
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="max-w-6xl mx-auto px-4 sm:px-6 py-6 sm:py-8 flex flex-col gap-6">
        {/* Tabs */}
        <div className="flex flex-wrap gap-2">
          <TabButton active={tab === 'overview'} onClick={() => setTab('overview')}>Overview</TabButton>
          <TabButton active={tab === 'invites'} onClick={() => setTab('invites')}>Invites</TabButton>
          <TabButton active={tab === 'cohorts'} onClick={() => setTab('cohorts')}>Cohorts</TabButton>
          <TabButton active={tab === 'audit'} onClick={() => setTab('audit')}>Audit Log</TabButton>
          <TabButton active={tab === 'builder'} onClick={() => setTab('builder')}>Builder</TabButton>
          <TabButton active={tab === 'webhooks'} onClick={() => setTab('webhooks')}>Webhooks</TabButton>
        </div>

        {/* Tab content */}
        {tab === 'overview' && <OverviewTab stats={stats} />}
        {tab === 'invites' && (
          <InvitesTab
            invites={invites}
            creating={creating}
            copied={copied}
            onCreateInvite={handleCreateInvite}
            onDelete={handleDelete}
            onCopyToken={copyToken}
            onExportCSV={handleExportCSV}
          />
        )}
        {tab === 'cohorts' && (
          <CohortsTab
            cohorts={cohorts}
            onCreateCohort={handleCreateCohort}
            onDeleteCohort={handleDeleteCohort}
          />
        )}
        {tab === 'audit' && <AuditLogTab entries={auditLog} />}
        {tab === 'builder' && (
          <BuilderTab
            questions={questions}
            onToggle={handleToggleQuestion}
            onCreate={handleCreateQuestion}
            onCreateEssay={handleCreateEssayQuestion}
          />
        )}
        {tab === 'webhooks' && (
          <WebhooksTab
            webhooks={webhooks}
            onCreateWebhook={handleCreateWebhook}
            onDeleteWebhook={handleDeleteWebhook}
          />
        )}
      </div>
    </div>
  );
}
