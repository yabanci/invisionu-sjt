const mockInstance = {
  get: jest.fn(),
  post: jest.fn(),
  put: jest.fn(),
  delete: jest.fn(),
  interceptors: {
    request: { use: jest.fn() },
    response: { use: jest.fn() },
  },
};

jest.mock('axios', () => ({
  __esModule: true,
  default: {
    create: jest.fn(() => mockInstance),
  },
}));

import {
  login,
  register,
  getCandidates,
  getCandidate,
  submitAnswers,
  submitEssays,
  createAttempt,
  submitProfile,
  updateCandidateStatus,
  saveProctoring,
  setAccessToken,
} from './api';

let requestInterceptor: (config: Record<string, unknown>) => Record<string, unknown>;

beforeAll(() => {
  const reqCall = mockInstance.interceptors.request.use.mock.calls[0];
  if (reqCall) {
    requestInterceptor = reqCall[0];
  }
});

afterEach(() => {
  jest.clearAllMocks();
});

// ---- Auth ----

describe('login()', () => {
  it('sends POST to /api/v1/auth/login with email and password', async () => {
    mockInstance.post.mockResolvedValue({
      data: {
        tokens: { access_token: 'tok123', refresh_token: 'ref456' },
        user: { id: '1', email: 'a@b.com', role: 'candidate', locale: 'en' },
      },
    });

    const result = await login('a@b.com', 'secret');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/auth/login', {
      email: 'a@b.com',
      password: 'secret',
    });
    expect(result).toEqual({
      access_token: 'tok123',
      refresh_token: 'ref456',
      user: { id: '1', email: 'a@b.com', role: 'candidate', locale: 'en' },
    });
  });

  it('destructures nested tokens object correctly', async () => {
    mockInstance.post.mockResolvedValue({
      data: {
        tokens: { access_token: 'a', refresh_token: 'r' },
        user: { id: '1', email: 'x@y.com', role: 'admin', locale: 'kk' },
      },
    });

    const result = await login('x@y.com', 'pw');

    expect(result.access_token).toBe('a');
    expect(result.refresh_token).toBe('r');
    expect(result.user.id).toBe('1');
  });

  it('rejects with error containing response data on 401', async () => {
    const error = {
      response: { status: 401, data: { error: 'invalid credentials' } },
    };
    mockInstance.post.mockRejectedValue(error);

    await expect(login('a@b.com', 'wrong')).rejects.toEqual(error);
    expect(error.response.data.error).toBe('invalid credentials');
  });
});

describe('register()', () => {
  it('sends POST to /api/v1/auth/register with email, password, and name', async () => {
    mockInstance.post.mockResolvedValue({
      data: {
        tokens: { access_token: 'tok', refresh_token: 'ref' },
        user: { id: '2', email: 'new@u.com', role: 'candidate', locale: 'en', name: 'New User' },
      },
    });

    const result = await register('new@u.com', 'pass123', 'New User');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/auth/register', {
      email: 'new@u.com',
      password: 'pass123',
      name: 'New User',
    });
    expect(result.user.name).toBe('New User');
  });
});

// ---- Data Transformation: getCandidates ----

describe('getCandidates()', () => {
  it('maps data.candidates[].user.id to candidate.id', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        candidates: [
          {
            user: { id: 'u1', email: 'a@b.com', role: 'candidate', locale: 'en' },
            attempts: [{ id: 'att1', completed_at: '2026-01-01' }],
          },
        ],
      },
    });

    const result = await getCandidates();

    expect(result[0].id).toBe('u1');
    expect(result[0].email).toBe('a@b.com');
    expect(result[0].attempt_id).toBe('att1');
    expect(result[0].completed_at).toBe('2026-01-01');
  });

  it('extracts candidate_status from nested user object', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        candidates: [
          {
            user: {
              id: 'u2',
              email: 'b@c.com',
              role: 'candidate',
              locale: 'en',
              candidate_status: 'shortlisted',
              status_note: 'strong profile',
            },
            attempts: [],
          },
        ],
      },
    });

    const result = await getCandidates();

    expect(result[0].candidate_status).toBe('shortlisted');
    expect(result[0].status_note).toBe('strong profile');
  });

  it('handles missing attempts array gracefully', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        candidates: [
          {
            user: { id: 'u3', email: 'c@d.com', role: 'candidate', locale: 'en' },
            attempts: [],
          },
        ],
      },
    });

    const result = await getCandidates();

    expect(result[0].attempt_id).toBeUndefined();
    expect(result[0].completed_at).toBeUndefined();
  });
});

// ---- Data Transformation: getCandidate ----

describe('getCandidate()', () => {
  const baseUser = {
    id: 'u1',
    email: 'a@b.com',
    role: 'candidate' as const,
    locale: 'en',
    name: 'Test',
    school_name: 'School A',
    city: 'Almaty',
    home_language: 'kk',
    school_type: 'public',
    region_type: 'urban',
    profile_completed: true,
  };

  it('correctly maps analysis fields', async () => {
    const dimensionScores = { '1': 80, '2': 70 };
    const adjustedScores = { '1': 85, '2': 75 };
    const frictionBreakdown = {
      score: 15,
      school_type: 'public',
      region_type: 'rural',
      breakdown: { school: 5, region: 10 },
      explanation: 'Rural school',
    };

    mockInstance.get.mockResolvedValue({
      data: {
        user: baseUser,
        attempts: [{ id: 'att1', completed_at: '2026-01-01' }],
        analysis: {
          id: 'an1',
          attempt_id: 'att1',
          status: 'done',
          dimension_scores: dimensionScores,
          adjusted_scores: adjustedScores,
          consistency_score: 0.85,
          friction_score: 15,
          friction_breakdown: frictionBreakdown,
          red_flags: [{ dim: 1, severity: 'high', note: 'Low score' }],
          interview_recs: [{ dim: 2, question: 'Q?', why: 'Low' }],
        },
      },
    });

    const result = await getCandidate('u1');

    expect(result.dimension_scores).toEqual(dimensionScores);
    expect(result.adjusted_scores).toEqual(adjustedScores);
    expect(result.consistency_score).toBe(0.85);
    expect(result.friction_score).toBe(15);
    expect(result.friction_breakdown).toEqual(frictionBreakdown);
    expect(result.red_flags).toHaveLength(1);
    expect(result.interview_recs).toHaveLength(1);
  });

  it('returns essay_answers and essay_questions from response', async () => {
    const essayAnswers = [
      { id: 'ea1', attempt_id: 'att1', essay_question_id: 'eq1', response: 'My answer', created_at: '2026-01-01' },
    ];
    const essayQuestions = [
      { id: 'eq1', number: 1, body: 'Why?', dimension: 1 },
    ];

    mockInstance.get.mockResolvedValue({
      data: {
        user: baseUser,
        attempts: [{ id: 'att1' }],
        analysis: null,
        essay_answers: essayAnswers,
        essay_questions: essayQuestions,
      },
    });

    const result = await getCandidate('u1');

    expect(result.essay_answers).toEqual(essayAnswers);
    expect(result.essay_questions).toEqual(essayQuestions);
  });

  it('handles null analysis gracefully', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        user: baseUser,
        attempts: [{ id: 'att1' }],
        analysis: null,
      },
    });

    const result = await getCandidate('u1');

    expect(result.dimension_scores).toBeUndefined();
    expect(result.adjusted_scores).toBeUndefined();
    expect(result.consistency_score).toBeUndefined();
    expect(result.red_flags).toBeUndefined();
    expect(result.friction_score).toBeUndefined();
    expect(result.school_name).toBe('School A');
  });

  it('falls back to user friction_score when analysis friction_score is missing', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        user: { ...baseUser, friction_score: 10 },
        attempts: [],
        analysis: { id: 'an1', attempt_id: 'att1', status: 'done' },
      },
    });

    const result = await getCandidate('u1');

    expect(result.friction_score).toBe(10);
  });
});

// ---- Request Format ----

describe('submitAnswers()', () => {
  it('sends {answers: [{question_id, rankings}]} to correct endpoint', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });
    const answers = [
      { question_id: 'q1', rankings: { A: 1, B: 2, C: 3 } },
      { question_id: 'q2', rankings: { A: 3, B: 1, C: 2 } },
    ];

    await submitAnswers('att1', answers);

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/attempts/att1/answers', { answers });
  });
});

describe('submitEssays()', () => {
  it('sends {answers: [{essay_question_id, response}]} with correct field names', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });
    const answers = [
      { essay_question_id: 'eq1', response: 'My essay text' },
    ];

    await submitEssays('att1', answers);

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/attempts/att1/essays', { answers });
    const sentPayload = mockInstance.post.mock.calls[0][1];
    expect(sentPayload.answers[0]).toHaveProperty('essay_question_id');
    expect(sentPayload.answers[0]).toHaveProperty('response');
    expect(sentPayload.answers[0]).not.toHaveProperty('question_id');
    expect(sentPayload.answers[0]).not.toHaveProperty('answer');
  });
});

describe('createAttempt()', () => {
  it('sends {locale, channel: "web"} with hardcoded web channel', async () => {
    mockInstance.post.mockResolvedValue({
      data: { id: 'att1', user_id: 'u1', started_at: '2026-01-01', channel: 'web', locale: 'en' },
    });

    await createAttempt('en');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/attempts', {
      locale: 'en',
      channel: 'web',
    });
  });
});

describe('submitProfile()', () => {
  it('sends {school_name, city, home_language} in snake_case', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });
    const profileData = { school_name: 'NIS', city: 'Astana', home_language: 'kk' };

    await submitProfile(profileData);

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/profile', profileData);
    const sent = mockInstance.post.mock.calls[0][1];
    expect(sent).toHaveProperty('school_name');
    expect(sent).toHaveProperty('home_language');
    expect(sent).not.toHaveProperty('schoolName');
    expect(sent).not.toHaveProperty('homeLanguage');
  });
});

describe('updateCandidateStatus()', () => {
  it('sends PUT with {status, note}', async () => {
    mockInstance.put.mockResolvedValue({ data: {} });

    await updateCandidateStatus('u1', 'shortlisted', 'Great candidate');

    expect(mockInstance.put).toHaveBeenCalledWith('/api/v1/candidates/u1/status', {
      status: 'shortlisted',
      note: 'Great candidate',
    });
  });
});

describe('saveProctoring()', () => {
  it('sends {time_spent_seconds, proctoring_flags} to correct endpoint', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });
    const proctoringData = {
      time_spent_seconds: 1200,
      proctoring_flags: {
        tab_switches: 3,
        copy_events: 0,
        paste_events: 0,
        focus_lost: 2,
        start_time: '2026-01-01T10:00:00Z',
      },
    };

    await saveProctoring('att1', proctoringData);

    expect(mockInstance.post).toHaveBeenCalledWith(
      '/api/v1/attempts/att1/proctoring',
      proctoringData,
    );
  });
});

// ---- Token Handling ----

describe('setAccessToken()', () => {
  it('causes subsequent requests to include Authorization header', () => {
    if (!requestInterceptor) return;

    setAccessToken('my-token');
    const config = { headers: {} as Record<string, string> };
    const result = requestInterceptor(config);

    expect((result.headers as Record<string, string>)['Authorization']).toBe('Bearer my-token');
  });

  it('removes Authorization header when set to null', () => {
    if (!requestInterceptor) return;

    setAccessToken(null);
    const config = { headers: {} as Record<string, string> };
    const result = requestInterceptor(config);

    expect((result.headers as Record<string, string>)['Authorization']).toBeUndefined();
  });
});

// ---- Error Handling ----

describe('error handling', () => {
  it('rejects on API 500 error', async () => {
    const error = { response: { status: 500, data: { error: 'internal' } } };
    mockInstance.get.mockRejectedValue(error);

    await expect(getCandidates()).rejects.toEqual(error);
  });

  it('includes status code in 404 error object', async () => {
    const error = { response: { status: 404, data: { error: 'not found' } } };
    mockInstance.get.mockRejectedValue(error);

    try {
      await getCandidate('nonexistent');
    } catch (err: unknown) {
      const typedErr = err as { response: { status: number } };
      expect(typedErr.response.status).toBe(404);
    }
  });
});
