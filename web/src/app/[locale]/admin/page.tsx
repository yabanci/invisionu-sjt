'use client';
import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { getStats, getInvites, createInvite, deleteInvite, exportCSV } from '@/lib/api';
import { useAuthStore } from '@/store/auth';
import type { Invite, Stats } from '@/lib/api';

function StatCard({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="rounded-xl border border-gray-800 bg-gray-900 p-6">
      <div className="text-sm text-gray-400 mb-1">{label}</div>
      <div className="text-3xl font-bold text-white">{value}</div>
    </div>
  );
}

export default function AdminPage() {
  const t = useTranslations('admin');
  const router = useRouter();
  const params = useParams();
  const locale = (params?.locale as string) ?? 'ru';
  const { user, _hasHydrated } = useAuthStore();

  const [stats, setStats] = useState<Stats | null>(null);
  const [invites, setInvites] = useState<Invite[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [copied, setCopied] = useState<string | null>(null);

  useEffect(() => {
    if (!_hasHydrated) return;
    if (!user) {
      router.push(`/${locale}/login`);
      return;
    }
    if (user.role !== 'admin') {
      router.push(`/${locale}`);
      return;
    }

    async function load() {
      const [s, inv] = await Promise.all([getStats().catch(() => null), getInvites().catch(() => [])]);
      setStats(s);
      setInvites(inv);
      setLoading(false);
    }
    load();
  }, [_hasHydrated, user, locale, router]);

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

  if (loading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="text-gray-400">Loading...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      <header className="border-b border-gray-800">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <Link href={`/${locale}`} className="text-xl font-bold text-indigo-400">
            inVision U
          </Link>
          <span className="text-sm text-gray-400">{t('title')}</span>
        </div>
      </header>

      <div className="max-w-6xl mx-auto px-6 py-8 flex flex-col gap-8">
        {/* Stats */}
        {stats && (
          <div>
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">{t('stats')}</h2>
            <div className="grid grid-cols-3 gap-4">
              <StatCard label={t('totalCandidates')} value={stats.total_candidates ?? 0} />
              <StatCard label="Completed" value={stats.completed ?? 0} />
              <StatCard label="Pending" value={stats.pending ?? 0} />
            </div>
          </div>
        )}

        {/* Invites */}
        <div>
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider">{t('invites')}</h2>
            <div className="flex gap-3">
              <button
                onClick={handleExportCSV}
                className="px-4 py-2 rounded-lg bg-gray-800 border border-gray-700 text-sm text-gray-300 hover:bg-gray-700 transition-colors"
              >
                {t('export')}
              </button>
              <button
                onClick={handleCreateInvite}
                disabled={creating}
                className="px-4 py-2 rounded-lg bg-indigo-600 text-sm font-semibold hover:bg-indigo-500 disabled:opacity-50 transition-colors"
              >
                {creating ? '...' : t('createInvite')}
              </button>
            </div>
          </div>

          <div className="rounded-xl border border-gray-800 overflow-hidden">
            <table className="w-full">
              <thead>
                <tr className="border-b border-gray-800 bg-gray-900">
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Token</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Created</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Expires</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase tracking-wider">Used</th>
                  <th className="px-6 py-3" />
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-800">
                {invites.map((inv) => (
                  <tr key={inv.id} className="hover:bg-gray-900/50 transition-colors">
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-2">
                        <code className="text-xs text-gray-300 font-mono bg-gray-800 px-2 py-1 rounded">
                          {inv.token.slice(0, 16)}...
                        </code>
                        <button
                          onClick={() => copyToken(inv.token)}
                          className="text-xs text-indigo-400 hover:text-indigo-300"
                        >
                          {copied === inv.token ? '✓' : 'Copy'}
                        </button>
                      </div>
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-400">
                      {new Date(inv.created_at).toLocaleDateString()}
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-400">
                      {inv.expires_at ? new Date(inv.expires_at).toLocaleDateString() : '—'}
                    </td>
                    <td className="px-6 py-4">
                      <span className={`text-xs font-medium ${inv.used_at ? 'text-green-400' : 'text-gray-500'}`}>
                        {inv.used_at ? 'Used' : 'Unused'}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-right">
                      <button
                        onClick={() => handleDelete(inv.id)}
                        className="text-sm text-red-400 hover:text-red-300 transition-colors"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
}
