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
  getNotifications,
  markNotificationRead,
  markAllNotificationsRead,
  getPreferences,
  setBlindMode,
  markOnboardingSeen,
  startInterview,
  sendInterviewMessage,
  getInterviewSession,
  getCandidateInterviews,
  getBehavioralTags,
  getWebhooks,
  createWebhook,
  deleteWebhook,
  getAdminQuestions,
  createQuestion,
  toggleQuestion,
  createEssayQuestion,
} from './api';

afterEach(() => {
  jest.clearAllMocks();
});

// ---- Notifications ----

describe('getNotifications()', () => {
  it('returns notifications array and unread_count from GET /api/v1/notifications', async () => {
    const payload = {
      notifications: [
        { id: 'n1', user_id: 'u1', type: 'info', title: 'Hello', read: false, created_at: '2026-01-01' },
      ],
      unread_count: 1,
    };
    mockInstance.get.mockResolvedValue({ data: payload });

    const result = await getNotifications();

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/notifications');
    expect(result.notifications).toHaveLength(1);
    expect(result.unread_count).toBe(1);
  });

  it('preserves all notification fields including optional body and target_url', async () => {
    const notification = {
      id: 'n2',
      user_id: 'u1',
      type: 'action',
      title: 'Review',
      body: 'Please review candidate',
      target_url: '/dashboard/u2',
      read: true,
      created_at: '2026-01-02',
    };
    mockInstance.get.mockResolvedValue({
      data: { notifications: [notification], unread_count: 0 },
    });

    const result = await getNotifications();

    expect(result.notifications[0].body).toBe('Please review candidate');
    expect(result.notifications[0].target_url).toBe('/dashboard/u2');
  });
});

describe('markNotificationRead()', () => {
  it('sends POST to /api/v1/notifications/:id/read', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });

    await markNotificationRead('n1');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/notifications/n1/read');
  });

  it('interpolates the notification id into the URL', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });

    await markNotificationRead('abc-123');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/notifications/abc-123/read');
  });
});

describe('markAllNotificationsRead()', () => {
  it('sends POST to /api/v1/notifications/read-all with no body', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });

    await markAllNotificationsRead();

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/notifications/read-all');
    expect(mockInstance.post).toHaveBeenCalledTimes(1);
  });
});

// ---- Preferences ----

describe('getPreferences()', () => {
  it('returns {blind_mode, onboarding_seen} from GET /api/v1/preferences', async () => {
    mockInstance.get.mockResolvedValue({
      data: { blind_mode: false, onboarding_seen: true },
    });

    const result = await getPreferences();

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/preferences');
    expect(result).toEqual({ blind_mode: false, onboarding_seen: true });
  });

  it('returns both booleans as false for new users', async () => {
    mockInstance.get.mockResolvedValue({
      data: { blind_mode: false, onboarding_seen: false },
    });

    const result = await getPreferences();

    expect(result.blind_mode).toBe(false);
    expect(result.onboarding_seen).toBe(false);
  });
});

describe('setBlindMode()', () => {
  it('sends PUT to /api/v1/preferences/blind-mode with {blind_mode: true}', async () => {
    mockInstance.put.mockResolvedValue({ data: {} });

    await setBlindMode(true);

    expect(mockInstance.put).toHaveBeenCalledWith('/api/v1/preferences/blind-mode', { blind_mode: true });
  });

  it('sends {blind_mode: false} when disabling', async () => {
    mockInstance.put.mockResolvedValue({ data: {} });

    await setBlindMode(false);

    expect(mockInstance.put).toHaveBeenCalledWith('/api/v1/preferences/blind-mode', { blind_mode: false });
  });
});

describe('markOnboardingSeen()', () => {
  it('sends POST to /api/v1/preferences/onboarding-seen', async () => {
    mockInstance.post.mockResolvedValue({ data: {} });

    await markOnboardingSeen();

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/preferences/onboarding-seen');
  });
});

// ---- Interview Simulator ----

describe('startInterview()', () => {
  it('sends POST to /api/v1/interviews with {attempt_id} and returns {session, message}', async () => {
    const session = {
      id: 's1',
      candidate_id: 'c1',
      attempt_id: 'att1',
      status: 'active',
      target_dimensions: [1, 3],
      created_at: '2026-01-01',
    };
    const message = {
      id: 'm1',
      session_id: 's1',
      role: 'interviewer',
      content: 'Tell me about...',
      dimension: 1,
      created_at: '2026-01-01',
    };
    mockInstance.post.mockResolvedValue({ data: { session, message } });

    const result = await startInterview('att1');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/interviews', { attempt_id: 'att1' });
    expect(result.session.id).toBe('s1');
    expect(result.message.role).toBe('interviewer');
  });
});

describe('sendInterviewMessage()', () => {
  it('sends POST with {content} and returns candidate_message, ai_message, session_completed', async () => {
    const candidateMsg = { id: 'm2', session_id: 's1', role: 'candidate', content: 'I think...', created_at: '2026-01-01' };
    const aiMsg = { id: 'm3', session_id: 's1', role: 'interviewer', content: 'Follow up...', dimension: 1, created_at: '2026-01-01' };
    mockInstance.post.mockResolvedValue({
      data: { candidate_message: candidateMsg, ai_message: aiMsg, session_completed: false },
    });

    const result = await sendInterviewMessage('s1', 'I think...');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/interviews/s1/messages', { content: 'I think...' });
    expect(result.candidate_message.id).toBe('m2');
    expect(result.ai_message?.id).toBe('m3');
    expect(result.session_completed).toBe(false);
  });

  it('returns null ai_message when session completes', async () => {
    mockInstance.post.mockResolvedValue({
      data: {
        candidate_message: { id: 'm4', session_id: 's1', role: 'candidate', content: 'Final answer', created_at: '2026-01-01' },
        ai_message: null,
        session_completed: true,
      },
    });

    const result = await sendInterviewMessage('s1', 'Final answer');

    expect(result.ai_message).toBeNull();
    expect(result.session_completed).toBe(true);
  });
});

describe('getInterviewSession()', () => {
  it('returns {session, messages} from GET /api/v1/interviews/:id', async () => {
    const session = { id: 's1', candidate_id: 'c1', attempt_id: 'att1', status: 'completed', target_dimensions: [1], created_at: '2026-01-01' };
    const messages = [
      { id: 'm1', session_id: 's1', role: 'interviewer', content: 'Q1', created_at: '2026-01-01' },
      { id: 'm2', session_id: 's1', role: 'candidate', content: 'A1', created_at: '2026-01-01' },
    ];
    mockInstance.get.mockResolvedValue({ data: { session, messages } });

    const result = await getInterviewSession('s1');

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/interviews/s1');
    expect(result.session.status).toBe('completed');
    expect(result.messages).toHaveLength(2);
  });
});

describe('getCandidateInterviews()', () => {
  it('returns sessions array from nested response', async () => {
    const sessions = [
      { id: 's1', candidate_id: 'c1', attempt_id: 'att1', status: 'completed', target_dimensions: [1], created_at: '2026-01-01' },
    ];
    mockInstance.get.mockResolvedValue({ data: { sessions } });

    const result = await getCandidateInterviews('c1');

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/candidates/c1/interviews');
    expect(result).toHaveLength(1);
    expect(result[0].id).toBe('s1');
  });

  it('returns empty array when sessions is missing', async () => {
    mockInstance.get.mockResolvedValue({ data: {} });

    const result = await getCandidateInterviews('c1');

    expect(result).toEqual([]);
  });
});

// ---- Behavioral Heatmap ----

describe('getBehavioralTags()', () => {
  it('returns {tags, patterns} from GET /api/v1/candidates/:id/behavioral', async () => {
    const tags = [{ tag: 'Empathetic', description: 'Shows empathy', strength: 0.85 }];
    const patterns = { collaboration: 0.9, leadership: 0.7 };
    mockInstance.get.mockResolvedValue({ data: { tags, patterns } });

    const result = await getBehavioralTags('c1');

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/candidates/c1/behavioral');
    expect(result.tags).toHaveLength(1);
    expect(result.tags[0].strength).toBe(0.85);
    expect(result.patterns).toEqual(patterns);
  });
});

// ---- Webhooks ----

describe('getWebhooks()', () => {
  it('returns webhooks array from nested response', async () => {
    const webhooks = [
      { id: 'w1', url: 'https://example.com/hook', events: ['candidate.completed'], active: true, created_at: '2026-01-01' },
    ];
    mockInstance.get.mockResolvedValue({ data: { webhooks } });

    const result = await getWebhooks();

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/admin/webhooks');
    expect(result).toHaveLength(1);
    expect(result[0].url).toBe('https://example.com/hook');
  });

  it('returns empty array when webhooks key is missing', async () => {
    mockInstance.get.mockResolvedValue({ data: {} });

    const result = await getWebhooks();

    expect(result).toEqual([]);
  });
});

describe('createWebhook()', () => {
  it('sends POST with {url, events, secret} to /api/v1/admin/webhooks', async () => {
    const webhook = { id: 'w1', url: 'https://example.com/hook', events: ['candidate.completed'], active: true, created_at: '2026-01-01' };
    mockInstance.post.mockResolvedValue({ data: webhook });

    const result = await createWebhook('https://example.com/hook', ['candidate.completed'], 'my-secret');

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/admin/webhooks', {
      url: 'https://example.com/hook',
      events: ['candidate.completed'],
      secret: 'my-secret',
    });
    expect(result.id).toBe('w1');
  });

  it('sends undefined secret when not provided', async () => {
    mockInstance.post.mockResolvedValue({ data: { id: 'w2', url: 'https://x.com', events: [], active: true, created_at: '2026-01-01' } });

    await createWebhook('https://x.com', []);

    const sentPayload = mockInstance.post.mock.calls[0][1];
    expect(sentPayload.secret).toBeUndefined();
  });
});

describe('deleteWebhook()', () => {
  it('sends DELETE to /api/v1/admin/webhooks/:id', async () => {
    mockInstance.delete.mockResolvedValue({ data: {} });

    await deleteWebhook('w1');

    expect(mockInstance.delete).toHaveBeenCalledWith('/api/v1/admin/webhooks/w1');
  });
});

// ---- Assessment Builder ----

describe('getAdminQuestions()', () => {
  it('returns {questions, total} from GET /api/v1/admin/questions', async () => {
    const payload = {
      questions: [{ id: 'q1', number: 1, technique: 'ranking', dimension: 1, body: 'Scenario?', options: [] }],
      total: 1,
    };
    mockInstance.get.mockResolvedValue({ data: payload });

    const result = await getAdminQuestions();

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/admin/questions');
    expect(result.questions).toHaveLength(1);
    expect(result.total).toBe(1);
  });
});

describe('createQuestion()', () => {
  it('sends POST with all fields to /api/v1/admin/questions', async () => {
    const questionData = {
      number: 5,
      technique: 'ranking',
      dimension: 2,
      body: 'What would you do?',
      context: 'You are in a meeting...',
      options: [
        { label: 'A', text: 'Speak up' },
        { label: 'B', text: 'Stay quiet' },
      ],
    };
    const created = { id: 'q5', ...questionData };
    mockInstance.post.mockResolvedValue({ data: created });

    const result = await createQuestion(questionData);

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/admin/questions', questionData);
    expect(result.id).toBe('q5');
    expect(result.options).toHaveLength(2);
  });

  it('sends optional context field when provided', async () => {
    const data = { number: 1, technique: 't', dimension: 1, body: 'B', context: 'C', options: [] };
    mockInstance.post.mockResolvedValue({ data: { id: 'q1', ...data } });

    await createQuestion(data);

    expect(mockInstance.post.mock.calls[0][1].context).toBe('C');
  });
});

describe('toggleQuestion()', () => {
  it('sends PUT with {active} to /api/v1/admin/questions/:id/toggle', async () => {
    mockInstance.put.mockResolvedValue({ data: {} });

    await toggleQuestion('q1', true);

    expect(mockInstance.put).toHaveBeenCalledWith('/api/v1/admin/questions/q1/toggle', { active: true });
  });

  it('sends {active: false} to deactivate', async () => {
    mockInstance.put.mockResolvedValue({ data: {} });

    await toggleQuestion('q1', false);

    expect(mockInstance.put).toHaveBeenCalledWith('/api/v1/admin/questions/q1/toggle', { active: false });
  });
});

describe('createEssayQuestion()', () => {
  it('sends POST with {number, body, dimension} to /api/v1/admin/essay-questions', async () => {
    const data = { number: 1, body: 'Why do you want to join?', dimension: 3 };
    const created = { id: 'eq1', ...data };
    mockInstance.post.mockResolvedValue({ data: created });

    const result = await createEssayQuestion(data);

    expect(mockInstance.post).toHaveBeenCalledWith('/api/v1/admin/essay-questions', data);
    expect(result.id).toBe('eq1');
    expect(result.body).toBe('Why do you want to join?');
  });
});
