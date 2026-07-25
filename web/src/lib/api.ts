const API_BASE = 'http://localhost:8080/api';

// WebSocket endpoint, derived from the API base (http→ws, /api→/ws).
export const WS_URL = API_BASE.replace(/^http/, 'ws').replace(/\/api$/, '/ws');

export interface User {
  id: string;
  username: string;
  email?: string;
  avatarUrl: string;
  bio: string;
  eloRatings: Record<string, number>;
  globalElo: number;
  tokens: number;
  rank: string;
  division: number;
  rankLabel: string;
  stats: {
    questionsSolved: number;
    questionsAsked: number;
    acceptRate: number;
    avgResponseTime: number;
    streak: number;
    bountyEarned: number;
  };
  createdAt: string;
}

export interface Question {
  id: string;
  authorId: string;
  author?: User;
  matchedExpertId?: string;
  matchedExpert?: User;
  title: string;
  description: string;
  code: string;
  anonymizedCode?: string;
  language: string;
  tags: string[];
  difficulty: string;
  minElo: number;
  status: string;
  bounty: number;
  answerCount: number;
  viewCount: number;
  answers?: Answer[];
  createdAt: string;
  matchedAt?: string;
}

export interface ExecutionResult {
  stdout: string;
  stderr: string;
  exitCode: number;
  durationMs: number;
  error?: string;
}

export interface Answer {
  id: string;
  questionId: string;
  authorId: string;
  author?: User;
  code: string;
  explanation: string;
  isAccepted: boolean;
  upvotes: number;
  downvotes: number;
  createdAt: string;
}

export interface LeaderboardEntry {
  rank: number;
  user: User;
  elo: number;
  language: string;
  tier: string;
  division: number;
  label: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  perPage: number;
  totalPages: number;
}

export interface Stats {
  totalUsers: number;
  totalQuestions: number;
  totalSolved: number;
  onlineNow: number;
  languages: Record<string, number>;
}

export interface AnonymizeResult {
  anonymized_code: string;
  language: string;
  secrets_redacted: number;
  secret_categories: string[];
  identifiers_anonymized: number;
  ast_parsed: boolean;
  ast_summary?: {
    total_identifiers: number;
    functions: number;
    types: number;
    variables: number;
  };
}

export interface QueueItem {
  questionId: string;
  authorId: string;
  language: string;
  difficulty: string;
  minElo: number;
  bounty: number;
  enqueuedAt: string;
  matchedTo: string;
  status: string;
}

export interface QueueExpert {
  userId: string;
  username: string;
  languages: string[];
  globalElo: number;
  available: boolean;
  activeJobs: number;
  joinedAt: string;
}

export interface QueueStatus {
  pending: number;
  matched: number;
  avgWaitSeconds: number;
  items: QueueItem[];
  experts: QueueExpert[];
  matchesToday: number;
}

// ApiError carries the HTTP status so callers can distinguish a real auth
// failure (401) from a transient network/abort error.
export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const token = localStorage.getItem('elocode_token');
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers: { ...headers, ...options?.headers } });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Unknown error' }));
    throw new ApiError(res.status, err.error || `HTTP ${res.status}`);
  }
  return res.json();
}

export const api = {
  // Auth
  register: (data: { username: string; email: string; password: string }) =>
    request<{ token: string; user: User }>('/auth/register', { method: 'POST', body: JSON.stringify(data) }),
  login: (data: { email: string; password: string }) =>
    request<{ token: string; user: User }>('/auth/login', { method: 'POST', body: JSON.stringify(data) }),
  getMe: () => request<User>('/me'),

  // Users
  getUser: (id: string) => request<User>(`/users/${id}`),
  getEloHistory: (id: string) => request<{ userId: string; language: string; oldElo: number; newElo: number; delta: number; createdAt: string }[]>(`/users/${id}/elo-history`),

  // Questions
  getQuestions: (params?: { language?: string; status?: string; page?: number }) => {
    const sp = new URLSearchParams();
    if (params?.language) sp.set('language', params.language);
    if (params?.status) sp.set('status', params.status);
    if (params?.page) sp.set('page', String(params.page));
    return request<PaginatedResponse<Question>>(`/questions?${sp}`);
  },
  getQuestion: (id: string) => request<Question>(`/questions/${id}`),
  createQuestion: (data: { title: string; description: string; code: string; language: string; tags: string[]; bounty: number }) =>
    request<Question>('/questions', { method: 'POST', body: JSON.stringify(data) }),

  // Answers
  createAnswer: (questionId: string, data: { code: string; explanation: string }) =>
    request<Answer>(`/questions/${questionId}/answers`, { method: 'POST', body: JSON.stringify(data) }),
  acceptAnswer: (answerId: string) =>
    request<{ status: string }>(`/answers/${answerId}/accept`, { method: 'POST' }),
  voteAnswer: (answerId: string, type: 'up' | 'down') =>
    request<{ status: string }>(`/answers/${answerId}/vote?type=${type}`, { method: 'POST' }),

  // Leaderboard & Stats
  getLeaderboard: (language?: string) =>
    request<LeaderboardEntry[]>(`/leaderboard?language=${language || 'global'}`),
  getStats: () => request<Stats>('/stats'),

  // Anonymizer
  anonymize: (data: { code: string; language: string; anonymize_names: boolean; redact_secrets: boolean; strip_comments: boolean }) =>
    request<AnonymizeResult>('/anonymize', { method: 'POST', body: JSON.stringify(data) }),

  // Queue
  getQueueStatus: () => request<QueueStatus>('/queue/status'),
  getExpertPool: () => request<QueueExpert[]>('/queue/experts'),
  joinExpertPool: (languages: string[]) => request<{status:string}>('/queue/join', { method: 'POST', body: JSON.stringify({languages}) }),
  leaveExpertPool: () => request<{status:string}>('/queue/leave', { method: 'POST' }),

  // Sandbox
  executeSandbox: (code: string, language: string) =>
    request<ExecutionResult>('/sandbox/execute', { method: 'POST', body: JSON.stringify({ code, language }) }),
};

