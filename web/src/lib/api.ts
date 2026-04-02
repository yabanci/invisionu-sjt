import axios from 'axios';

const BASE_URL = '';  // all requests go to same-origin /api/v1/* → proxied server-side to backend

const api = axios.create({ baseURL: BASE_URL });

let _accessToken: string | null = null;
export function setAccessToken(token: string | null) { _accessToken = token; }

api.interceptors.request.use((config) => {
  if (_accessToken) config.headers['Authorization'] = `Bearer ${_accessToken}`;
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    const status = err?.response?.status;
    const url = err?.config?.url;
    const data = err?.response?.data;
    console.error(`[api] ${status} ${url}`, data);
    return Promise.reject(err);
  },
);
// ---- Types ----

export interface User {
  id: string;
  email: string;
  role: 'candidate' | 'committee' | 'admin';
  locale: string;
  name?: string;
}

export interface Option {
  label: string;
  text: string;
}

export interface Question {
  id: string;
  number: number;
  technique: string;
  dimension: number;
  body: string;
  context?: string;
  options: Option[];
}

export interface Attempt {
  id: string;
  user_id: string;
  started_at: string;
  completed_at?: string;
  channel: string;
  locale: string;
}

export interface AnswerInput {
  question_id: string;
  rankings: Record<string, number>;
}

export interface RedFlag {
  dim: number;
  severity: 'low' | 'medium' | 'high';
  note: string;
}

export interface InterviewRec {
  dim: number;
  question: string;
  why: string;
}

export interface Analysis {
  id: string;
  attempt_id: string;
  status: 'pending' | 'processing' | 'done' | 'failed';
  dimension_scores?: Record<string, number>;
  red_flags?: RedFlag[];
  interview_recs?: InterviewRec[];
  consistency_score?: number;
  essay_scores?: EssayScoreResult;
}

export interface EssayQuestion {
  id: string;
  number: number;
  body: string;
  dimension: number;
}

export interface EssayAnswerInput {
  essay_question_id: string;
  response: string;
}

export interface PerEssayScore {
  essay_question_id: string;
  critical_thinking: number;
  argumentation: number;
  self_reflection: number;
  specificity: number;
  score: number;
  feedback?: string;
}

export interface EssayScoreResult {
  per_essay: PerEssayScore[];
  overall: number;
}

export interface CandidateBackground {
  school_name?: string;
  city?: string;
  school_type?: string;
  home_language?: string;
  region_type?: string;
  friction_score?: number;
  profile_completed?: boolean;
}

export interface Candidate extends CandidateBackground {
  id: string;
  email?: string;
  name?: string;
  attempt_id?: string;
  completed_at?: string;
  dimension_scores?: Record<string, number>;
  adjusted_scores?: Record<string, number>;
  consistency_score?: number;
  friction_breakdown?: FrictionBreakdown;
}

export interface FrictionBreakdown {
  score: number;
  school_type: string;
  region_type: string;
  breakdown: Record<string, number>;
  explanation: string;
}

export interface EssayAnswerResponse {
  id: string;
  attempt_id: string;
  essay_question_id: string;
  response: string;
  created_at: string;
}

export interface CandidateProfile extends Candidate {
  red_flags?: RedFlag[];
  interview_recs?: InterviewRec[];
  essay_scores?: EssayScoreResult;
  essay_answers?: EssayAnswerResponse[];
  essay_questions?: EssayQuestion[];
}

export interface UserProfile {
  profile_completed: boolean;
  school_name?: string;
  city?: string;
  home_language?: string;
  school_type?: string;
  region_type?: string;
}

export interface Invite {
  id: string;
  token: string;
  created_at: string;
  expires_at?: string;
  used_at?: string;
}

export interface Stats {
  total_candidates: number;
  completed: number;
  pending: number;
  average_scores: Record<string, number>;
}

// ---- Auth ----

export async function login(
  email: string,
  password: string,
): Promise<{ access_token: string; refresh_token: string; user: User }> {
  const res = await api.post('/api/v1/auth/login', { email, password });
  // API returns {tokens: {access_token, refresh_token}, user}
  const { tokens, user } = res.data;
  return { access_token: tokens.access_token, refresh_token: tokens.refresh_token, user };
}

export async function register(
  email: string,
  password: string,
  name: string,
): Promise<{ access_token: string; refresh_token: string; user: User }> {
  const res = await api.post('/api/v1/auth/register', { email, password, name });
  const { tokens, user } = res.data;
  return { access_token: tokens.access_token, refresh_token: tokens.refresh_token, user };
}

// ---- Questions ----

export async function getQuestions(
  page = 1,
  limit = 10,
): Promise<{ questions: Question[]; total: number; page: number }> {
  const res = await api.get('/api/v1/questions', { params: { page, limit } });
  return res.data as { questions: Question[]; total: number; page: number };
}

// ---- Attempts ----

export async function createAttempt(locale: string): Promise<Attempt> {
  const res = await api.post('/api/v1/attempts', { locale, channel: 'web' });
  return res.data as Attempt;
}

export async function getAttempt(id: string): Promise<Attempt> {
  const res = await api.get(`/api/v1/attempts/${id}`);
  return res.data as Attempt;
}

export async function submitAnswers(attemptId: string, answers: AnswerInput[]): Promise<void> {
  await api.post(`/api/v1/attempts/${attemptId}/answers`, { answers });
}

export async function completeAttempt(id: string): Promise<void> {
  await api.post(`/api/v1/attempts/${id}/complete`);
}

// ---- Essays ----

export async function getEssayQuestions(): Promise<EssayQuestion[]> {
  const res = await api.get('/api/v1/essays/questions');
  return res.data as EssayQuestion[];
}

export async function submitEssays(attemptId: string, answers: EssayAnswerInput[]): Promise<void> {
  await api.post(`/api/v1/attempts/${attemptId}/essays`, { answers });
}

// ---- Analysis ----

export async function getAnalysis(attemptId: string): Promise<Analysis> {
  const res = await api.get(`/api/v1/analysis/${attemptId}`);
  return res.data as Analysis;
}

// ---- Committee ----

export async function getCandidates(): Promise<Candidate[]> {
  const res = await api.get('/api/v1/candidates');
  const data = res.data as {
    candidates: Array<{ user: User & CandidateBackground; attempts: Attempt[] }>;
  };
  return data.candidates.map((c) => {
    const lastAttempt = c.attempts?.[0];
    return {
      id: c.user.id,
      email: c.user.email,
      name: c.user.name,
      attempt_id: lastAttempt?.id,
      completed_at: lastAttempt?.completed_at,
      school_type: c.user.school_type,
      region_type: c.user.region_type,
      friction_score: c.user.friction_score,
      profile_completed: c.user.profile_completed,
    };
  });
}

export async function getCandidate(id: string): Promise<CandidateProfile> {
  const res = await api.get(`/api/v1/candidates/${id}`);
  const data = res.data as {
    user: User & CandidateBackground;
    attempts: Attempt[];
    analysis: (Analysis & {
      friction_score?: number;
      adjusted_scores?: Record<string, number>;
      friction_breakdown?: FrictionBreakdown;
    }) | null;
    essay_answers?: EssayAnswerResponse[];
    essay_questions?: EssayQuestion[];
  };
  const lastAttempt = data.attempts?.[0];
  return {
    id: data.user.id,
    email: data.user.email,
    name: data.user.name,
    attempt_id: lastAttempt?.id,
    completed_at: lastAttempt?.completed_at,
    dimension_scores: data.analysis?.dimension_scores,
    adjusted_scores: data.analysis?.adjusted_scores,
    consistency_score: data.analysis?.consistency_score,
    red_flags: data.analysis?.red_flags,
    interview_recs: data.analysis?.interview_recs,
    essay_scores: (data.analysis as unknown as Record<string, unknown>)?.essay_scores as EssayScoreResult | undefined,
    friction_score: data.analysis?.friction_score ?? data.user.friction_score,
    friction_breakdown: data.analysis?.friction_breakdown,
    school_name: data.user.school_name,
    city: data.user.city,
    school_type: data.user.school_type,
    home_language: data.user.home_language,
    region_type: data.user.region_type,
    profile_completed: data.user.profile_completed,
    essay_answers: data.essay_answers,
    essay_questions: data.essay_questions,
  };
}

// ---- Profile ----

export async function getProfile(): Promise<UserProfile> {
  const res = await api.get('/api/v1/profile');
  return res.data as UserProfile;
}

export async function submitProfile(data: {
  school_name: string;
  city: string;
  home_language: string;
}): Promise<void> {
  await api.post('/api/v1/profile', data);
}

// ---- Admin ----

export async function getInvites(): Promise<Invite[]> {
  const res = await api.get('/api/v1/admin/invites');
  const data = res.data as { invites: Invite[] };
  return data.invites;
}

export async function createInvite(count: number): Promise<Invite[]> {
  const res = await api.post('/api/v1/admin/invites', { count });
  const data = res.data as { invites: Invite[] };
  return data.invites;
}

export async function deleteInvite(id: string): Promise<void> {
  await api.delete(`/api/v1/admin/invites/${id}`);
}

export async function getStats(): Promise<Stats> {
  const res = await api.get('/api/v1/admin/stats');
  return res.data as Stats;
}

export async function exportCSV(): Promise<Blob> {
  const res = await api.get('/api/v1/admin/export/csv', { responseType: 'blob' });
  return res.data as Blob;
}
