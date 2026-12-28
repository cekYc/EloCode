import type {
  AnonymizeOptions, AnonymizeResult, Answer, ExecutionResult, LeaderboardEntry, NameChoices,
  Question, QuestionPage, QueueStatus, Stats, User, VoteResult,
} from './types';

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api';

const TOKEN_KEY = 'elocode_token';

export const token = {
  get: () => localStorage.getItem(TOKEN_KEY),
  set: (value: string) => localStorage.setItem(TOKEN_KEY, value),
  clear: () => localStorage.removeItem(TOKEN_KEY),
};

export function liveUrl(accessToken: string | null): string {
  const url = API_URL.replace(/^http/, 'ws').replace(/\/api\/?$/, '/ws');
  return accessToken ? `${url}?token=${encodeURIComponent(accessToken)}` : url;
}

/** A request the server answered with an error, or status 0 when it did not answer. */
export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
  }
}

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : 'Something went wrong';
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers({ 'Content-Type': 'application/json' });
  const accessToken = token.get();
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`);

  const response = await fetch(API_URL + path, { ...options, headers }).catch(() => {
    throw new ApiError(0, 'Cannot reach the EloCode server. Check that it is running.');
  });
  const body = await response.json().catch(() => null);
  if (!response.ok) {
    throw new ApiError(response.status, body?.error ?? `The server answered with status ${response.status}`);
  }
  return body as T;
}

const post = <T>(path: string, body?: unknown) =>
  request<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) });

type Session = { token: string; user: User };

export const api = {
  register: (data: { username: string; email: string; password: string }) => post<Session>('/auth/register', data),
  login: (data: { email: string; password: string }) => post<Session>('/auth/login', data),
  getMe: () => request<User>('/me'),
  getUser: (id: string) => request<User>(`/users/${id}`),

  getQuestions: (filter: { language: string; status: string; page: number }) => {
    const query = new URLSearchParams({ page: String(filter.page) });
    if (filter.language) query.set('language', filter.language);
    if (filter.status) query.set('status', filter.status);
    return request<QuestionPage>(`/questions?${query}`);
  },
  getQuestion: (id: string) => request<Question>(`/questions/${id}`),
  createQuestion: (data: {
    title: string; description: string; code: string; language: string; tags: string[]; bounty: number;
    keepNames: string[]; hideNames: string[];
  }) => post<Question>('/questions', data),

  createAnswer: (questionId: string, data: { code: string; explanation: string }) =>
    post<Answer>(`/questions/${questionId}/answers`, data),
  acceptAnswer: (id: string) => post(`/answers/${id}/accept`),
  voteAnswer: (id: string, type: 'up' | 'down') => post<VoteResult>(`/answers/${id}/vote?type=${type}`),

  getLeaderboard: (language: string) =>
    request<LeaderboardEntry[]>(`/leaderboard?language=${encodeURIComponent(language || 'global')}`),
  getStats: () => request<Stats>('/stats'),

  anonymize: (code: string, language: string, options: Partial<AnonymizeOptions>, { keep, hide }: NameChoices) =>
    post<AnonymizeResult>('/anonymize', { code, language, ...options, include_mappings: true, keep_names: keep, hide_names: hide }),

  getQueueStatus: () => request<QueueStatus>('/queue/status'),
  joinExpertPool: (languages: string[]) => post('/queue/join', { languages }),
  leaveExpertPool: () => post('/queue/leave'),

  getSandbox: () => request<{ enabled: boolean }>('/sandbox'),
  runCode: (code: string, language: string) => post<ExecutionResult>('/sandbox/execute', { code, language }),
};
