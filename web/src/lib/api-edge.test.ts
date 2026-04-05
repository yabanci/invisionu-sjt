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
  getCandidates,
  getCandidate,
  getAnalysis,
  exportCSV,
  getStats,
  streamAnalysis,
} from './api';

afterEach(() => {
  jest.clearAllMocks();
});

describe('getCandidates() edge cases', () => {
  it('returns empty array when candidates list is empty', async () => {
    mockInstance.get.mockResolvedValue({
      data: { candidates: [] },
    });

    const result = await getCandidates();

    expect(result).toEqual([]);
  });
});

describe('getCandidate() edge cases', () => {
  it('handles user with no profile (all profile fields null)', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        user: {
          id: 'u1',
          email: 'a@b.com',
          role: 'candidate',
          locale: 'en',
          school_name: null,
          city: null,
          school_type: null,
          home_language: null,
          region_type: null,
          friction_score: null,
          profile_completed: false,
        },
        attempts: [],
        analysis: null,
      },
    });

    const result = await getCandidate('u1');

    expect(result.id).toBe('u1');
    expect(result.school_name).toBeNull();
    expect(result.city).toBeNull();
    expect(result.profile_completed).toBe(false);
    expect(result.dimension_scores).toBeUndefined();
  });
});

describe('getAnalysis() edge cases', () => {
  it('returns object with undefined scores when status is pending', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        id: 'an1',
        attempt_id: 'att1',
        status: 'pending',
      },
    });

    const result = await getAnalysis('att1');

    expect(result.status).toBe('pending');
    expect(result.dimension_scores).toBeUndefined();
    expect(result.consistency_score).toBeUndefined();
    expect(result.red_flags).toBeUndefined();
  });
});

describe('exportCSV()', () => {
  it('requests with responseType blob and returns blob data', async () => {
    const blob = new Blob(['id,name\n1,Test'], { type: 'text/csv' });
    mockInstance.get.mockResolvedValue({ data: blob });

    const result = await exportCSV();

    expect(mockInstance.get).toHaveBeenCalledWith('/api/v1/admin/export/csv', {
      responseType: 'blob',
    });
    expect(result).toBeInstanceOf(Blob);
  });
});

describe('getStats() edge cases', () => {
  it('handles missing status_breakdown field (old API format)', async () => {
    mockInstance.get.mockResolvedValue({
      data: {
        total_candidates: 10,
        completed: 5,
        pending: 5,
        average_scores: { '1': 70, '2': 65 },
      },
    });

    const result = await getStats();

    expect(result.total_candidates).toBe(10);
    expect(result.status_breakdown).toBeUndefined();
  });
});

describe('streamAnalysis()', () => {
  it('creates EventSource with correct URL format', () => {
    const originalEventSource = global.EventSource;
    const mockAddEventListener = jest.fn();
    const MockEventSource = jest.fn().mockImplementation(() => ({
      addEventListener: mockAddEventListener,
      close: jest.fn(),
    }));
    global.EventSource = MockEventSource as unknown as typeof EventSource;

    const onEvent = jest.fn();
    const es = streamAnalysis('att1', 'my-token', onEvent);

    expect(MockEventSource).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/analysis/att1/stream?token=my-token',
    );
    expect(mockAddEventListener).toHaveBeenCalledWith('analysis', expect.any(Function));

    global.EventSource = originalEventSource;
  });

  it('parses analysis event data and passes to callback', () => {
    const originalEventSource = global.EventSource;
    let capturedListener: ((e: unknown) => void) | undefined;
    const MockEventSource = jest.fn().mockImplementation(() => ({
      addEventListener: jest.fn((event: string, listener: (e: unknown) => void) => {
        if (event === 'analysis') capturedListener = listener;
      }),
      close: jest.fn(),
    }));
    global.EventSource = MockEventSource as unknown as typeof EventSource;

    const onEvent = jest.fn();
    streamAnalysis('att1', 'tok', onEvent);

    expect(capturedListener).toBeDefined();
    capturedListener!({ data: JSON.stringify({ status: 'done', scores: { '1': 80 } }) });
    expect(onEvent).toHaveBeenCalledWith({ status: 'done', scores: { '1': 80 } });

    global.EventSource = originalEventSource;
  });

  it('ignores malformed JSON in event data', () => {
    const originalEventSource = global.EventSource;
    let capturedListener: ((e: unknown) => void) | undefined;
    const MockEventSource = jest.fn().mockImplementation(() => ({
      addEventListener: jest.fn((event: string, listener: (e: unknown) => void) => {
        if (event === 'analysis') capturedListener = listener;
      }),
      close: jest.fn(),
    }));
    global.EventSource = MockEventSource as unknown as typeof EventSource;

    const onEvent = jest.fn();
    streamAnalysis('att1', 'tok', onEvent);

    capturedListener!({ data: 'not-json{{{' });
    expect(onEvent).not.toHaveBeenCalled();

    global.EventSource = originalEventSource;
  });
});
