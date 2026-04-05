import axios from 'axios';

const BASE_URL = '';  // all requests go to same-origin /api/v1/* → proxied server-side to backend

const api = axios.create({ baseURL: BASE_URL });

let _accessToken: string | null = null;
export function setAccessToken(token: string | null) { _accessToken = token; }

api.interceptors.request.use((config) => {
  // Primary: use in-memory token
  let token = _accessToken;
  // Fallback: read from sessionStorage if in-memory token is lost (page refresh)
  if (!token && typeof window !== 'undefined') {
    try {
      const stored = sessionStorage.getItem('auth-store');
      if (stored) {
        const parsed = JSON.parse(stored);
        token = parsed?.state?.accessToken ?? null;
        if (token) _accessToken = token; // restore in-memory
      }
    } catch {
      // ignore parse errors
    }
  }
  if (token) config.headers['Authorization'] = `Bearer ${token}`;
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
  candidate_status?: CandidateStatusType;
  status_note?: string;
  status_changed_at?: string;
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
  dimension_explanations?: Record<string, string>;
  growth_areas?: GrowthArea[];
}

export interface GrowthArea {
  dimension: number;
  name: string;
  potential: string;
  confidence: string;
  reasoning: string;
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

export interface AutomationMetrics {
  avg_processing_ms: number;
  total_processed: number;
  manual_hours_equivalent: number;
  ai_minutes_total: number;
  time_saved_percent: string;
  manual_minutes_per_candidate: number;
}

export interface Stats {
  total_candidates: number;
  completed: number;
  pending: number;
  average_scores: Record<string, number>;
  status_breakdown?: Record<string, number>;
  dimension_averages?: Record<string, number>;
  total_invites?: number;
  used_invites?: number;
  automation?: AutomationMetrics;
}

export type CandidateStatusType = 'pending' | 'shortlisted' | 'waitlisted' | 'rejected';

export interface Cohort {
  id: string;
  name: string;
  description?: string;
  starts_at?: string;
  ends_at?: string;
  active: boolean;
  created_at: string;
}

export interface AuditEntry {
  id: string;
  actor_id: string;
  action: string;
  target_type: string;
  target_id?: string;
  metadata?: Record<string, unknown>;
  created_at: string;
  actor_name?: string;
}

export interface ProctoringData {
  tab_switches: number;
  copy_events: number;
  paste_events: number;
  focus_lost: number;
  start_time: string;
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

export async function getAttemptDetails(attemptId: string): Promise<{
  attempt: Attempt;
  answers: { id: string; question_id: string; rankings: Record<string, number>; answered_at: string }[];
}> {
  const res = await api.get(`/api/v1/attempts/${attemptId}`);
  return res.data as {
    attempt: Attempt;
    answers: { id: string; question_id: string; rankings: Record<string, number>; answered_at: string }[];
  };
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
    candidates: Array<{
      user: User & CandidateBackground;
      attempts: Attempt[];
      analysis_summary?: {
        dimension_scores?: Record<string, number>;
        consistency_score?: number;
        essay_scores?: EssayScoreResult;
      };
    }>;
  };
  return data.candidates.map((c) => {
    const lastAttempt = c.attempts?.[0];
    const summary = c.analysis_summary;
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
      candidate_status: (c.user as unknown as Record<string, unknown>).candidate_status as Candidate['candidate_status'],
      status_note: (c.user as unknown as Record<string, unknown>).status_note as string | undefined,
      dimension_scores: summary?.dimension_scores,
      consistency_score: summary?.consistency_score,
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
    dimension_explanations: (data.analysis as unknown as Record<string, unknown>)?.dimension_explanations as Record<string, string> | undefined,
    growth_areas: (data.analysis as unknown as Record<string, unknown>)?.growth_areas as GrowthArea[] | undefined,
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

// ---- Shortlist ----

export async function updateCandidateStatus(id: string, status: CandidateStatusType, note: string): Promise<void> {
  await api.put(`/api/v1/candidates/${id}/status`, { status, note });
}

// ---- Proctoring ----

export async function saveProctoring(attemptId: string, data: { time_spent_seconds: number; proctoring_flags: ProctoringData }): Promise<void> {
  await api.post(`/api/v1/attempts/${attemptId}/proctoring`, data);
}

// ---- Cohorts ----

export async function getCohorts(): Promise<Cohort[]> {
  const res = await api.get('/api/v1/admin/cohorts');
  return (res.data as { cohorts: Cohort[] }).cohorts ?? [];
}

export async function createCohort(name: string, description?: string): Promise<Cohort> {
  const res = await api.post('/api/v1/admin/cohorts', { name, description });
  return res.data as Cohort;
}

export async function deleteCohort(id: string): Promise<void> {
  await api.delete(`/api/v1/admin/cohorts/${id}`);
}

// ---- Audit ----

export async function getAuditLog(): Promise<AuditEntry[]> {
  const res = await api.get('/api/v1/admin/audit');
  return (res.data as { entries: AuditEntry[] }).entries ?? [];
}

// ---- SSE ----

export function streamAnalysis(attemptId: string, token: string, onEvent: (data: Record<string, unknown>) => void): EventSource {
  const url = `${process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080'}/api/v1/analysis/${attemptId}/stream?token=${token}`;
  const es = new EventSource(url);
  es.addEventListener('analysis', (e) => {
    try {
      const data = JSON.parse((e as MessageEvent).data);
      onEvent(data);
    } catch {
      // ignore parse errors
    }
  });
  return es;
}

// ---- My Status (candidate self-check) ----

export interface MyStatus {
  has_attempt: boolean;
  completed: boolean;
  has_analysis: boolean;
  has_scores?: boolean;
  attempt_id: string | null;
  analysis_status: string | null;
}

export async function getMyStatus(): Promise<MyStatus> {
  const res = await api.get('/api/v1/my-status');
  return res.data as MyStatus;
}

// ---- Notifications ----

export interface NotificationItem {
  id: string;
  user_id: string;
  type: string;
  title: string;
  body?: string;
  target_url?: string;
  read: boolean;
  created_at: string;
}

export async function getNotifications(): Promise<{ notifications: NotificationItem[]; unread_count: number }> {
  const res = await api.get('/api/v1/notifications');
  return res.data as { notifications: NotificationItem[]; unread_count: number };
}

export async function markNotificationRead(id: string): Promise<void> {
  await api.post(`/api/v1/notifications/${id}/read`);
}

export async function markAllNotificationsRead(): Promise<void> {
  await api.post('/api/v1/notifications/read-all');
}

// ---- Preferences ----

export interface UserPreferences {
  blind_mode: boolean;
  onboarding_seen: boolean;
}

export async function getPreferences(): Promise<UserPreferences> {
  const res = await api.get('/api/v1/preferences');
  return res.data as UserPreferences;
}

export async function setBlindMode(enabled: boolean): Promise<void> {
  await api.put('/api/v1/preferences/blind-mode', { blind_mode: enabled });
}

export async function markOnboardingSeen(): Promise<void> {
  await api.post('/api/v1/preferences/onboarding-seen');
}

// ---- Interview Simulator ----

export interface InterviewSession {
  id: string;
  candidate_id: string;
  attempt_id: string;
  status: 'active' | 'completed';
  target_dimensions: number[];
  created_at: string;
  completed_at?: string;
}

export interface InterviewMessage {
  id: string;
  session_id: string;
  role: 'interviewer' | 'candidate';
  content: string;
  dimension?: number;
  created_at: string;
}

export async function startInterview(attemptId: string): Promise<{ session: InterviewSession; message: InterviewMessage }> {
  const res = await api.post('/api/v1/interviews', { attempt_id: attemptId });
  return res.data as { session: InterviewSession; message: InterviewMessage };
}

export async function sendInterviewMessage(sessionId: string, content: string): Promise<{
  candidate_message: InterviewMessage;
  ai_message: InterviewMessage | null;
  session_completed: boolean;
}> {
  const res = await api.post(`/api/v1/interviews/${sessionId}/messages`, { content });
  return res.data as { candidate_message: InterviewMessage; ai_message: InterviewMessage | null; session_completed: boolean };
}

export async function getInterviewSession(sessionId: string): Promise<{ session: InterviewSession; messages: InterviewMessage[] }> {
  const res = await api.get(`/api/v1/interviews/${sessionId}`);
  return res.data as { session: InterviewSession; messages: InterviewMessage[] };
}

export async function getCandidateInterviews(candidateId: string): Promise<InterviewSession[]> {
  const res = await api.get(`/api/v1/candidates/${candidateId}/interviews`);
  return (res.data as { sessions: InterviewSession[] }).sessions ?? [];
}

// ---- Behavioral Heatmap ----

export interface BehavioralTag {
  tag: string;
  description: string;
  strength: number;
}

export async function getBehavioralTags(candidateId: string): Promise<{ tags: BehavioralTag[]; patterns: Record<string, number> }> {
  const res = await api.get(`/api/v1/candidates/${candidateId}/behavioral`);
  return res.data as { tags: BehavioralTag[]; patterns: Record<string, number> };
}

// ---- Webhooks ----

export interface WebhookConfig {
  id: string;
  url: string;
  events: string[];
  active: boolean;
  created_at: string;
}

export async function getWebhooks(): Promise<WebhookConfig[]> {
  const res = await api.get('/api/v1/admin/webhooks');
  return (res.data as { webhooks: WebhookConfig[] }).webhooks ?? [];
}

export async function createWebhook(url: string, events: string[], secret?: string): Promise<WebhookConfig> {
  const res = await api.post('/api/v1/admin/webhooks', { url, events, secret });
  return res.data as WebhookConfig;
}

export async function deleteWebhook(id: string): Promise<void> {
  await api.delete(`/api/v1/admin/webhooks/${id}`);
}

// ---- Assessment Builder ----

export async function getAdminQuestions(): Promise<{ questions: Question[]; total: number }> {
  const res = await api.get('/api/v1/admin/questions');
  return res.data as { questions: Question[]; total: number };
}

export async function createQuestion(data: {
  number: number;
  technique: string;
  dimension: number;
  body: string;
  context?: string;
  options: { label: string; text: string }[];
}): Promise<Question> {
  const res = await api.post('/api/v1/admin/questions', data);
  return res.data as Question;
}

export async function toggleQuestion(id: string, active: boolean): Promise<void> {
  await api.put(`/api/v1/admin/questions/${id}/toggle`, { active });
}

export async function createEssayQuestion(data: { number: number; body: string; dimension: number }): Promise<EssayQuestion> {
  const res = await api.post('/api/v1/admin/essay-questions', data);
  return res.data as EssayQuestion;
}
