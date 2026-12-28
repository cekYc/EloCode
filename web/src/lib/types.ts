// The shapes the backend sends (backend/internal/models).

export type Difficulty = 'easy' | 'medium' | 'hard' | 'expert';
export type QuestionStatus = 'open' | 'solved' | 'expired' | 'closed';

export interface User {
  id: string;
  username: string;
  email?: string; // only for yourself
  bio: string;
  eloRatings: Record<string, number>;
  globalElo: number;
  tokens: number; // only for yourself
  rank: string;
  rankLabel: string;
  stats: {
    questionsSolved: number;
    questionsAsked: number;
    acceptRate: number;
    avgResponseTime: number; // seconds
    streak: number;
    bountyEarned: number;
  };
  createdAt: string;
}

export interface Question {
  id: string;
  authorId: string;
  author?: User;
  matchedExpert?: User;
  title: string;
  description: string;
  code: string; // empty unless you are the author
  anonymizedCode?: string;
  language: string;
  tags: string[];
  difficulty: Difficulty;
  minElo: number;
  status: QuestionStatus;
  bounty: number;
  answerCount: number;
  viewCount: number;
  answers?: Answer[];
  createdAt: string;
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

export interface QuestionPage {
  data: Question[];
  total: number;
  page: number;
  totalPages: number;
}

export interface VoteResult {
  upvotes: number;
  downvotes: number;
  vote: -1 | 0 | 1;
}

export interface LeaderboardEntry {
  rank: number;
  user: User;
  elo: number;
  tier: string;
  label: string;
}

export interface Stats {
  totalUsers: number;
  totalQuestions: number;
  totalSolved: number;
  onlineNow: number;
}

export interface AnonymizeOptions {
  anonymize_names: boolean;
  redact_secrets: boolean;
  strip_comments: boolean;
  hide_words: string[]; // also replaced inside longer names
  known_names: NameMapping[]; // replacements from earlier code, used again
}

/** Which name was replaced with what. */
export interface NameMapping {
  original: string;
  anonymized: string;
}

/** Corrections to what is masked. */
export interface NameChoices {
  keep: string[]; // names or import paths that stay readable
  hide: string[]; // names or words that are always masked
}

export interface AnonymizeResult {
  anonymized_code: string;
  secrets_redacted: number;
  secret_categories: string[];
  identifiers_anonymized: number;
  visible_names: string[]; // possibly your own, but left readable
  name_mappings?: NameMapping[];
}

export interface ExecutionResult {
  stdout: string;
  stderr: string;
  exitCode: number;
  durationMs: number;
  error?: string;
  secretsRedacted: number;
}

export interface QueueItem {
  questionId: string;
  title: string;
  language: string;
  difficulty: Difficulty;
  bounty: number;
  enqueuedAt: string;
  status: 'pending' | 'matched';
}

export interface Expert {
  userId: string;
  username: string;
  languages: string[];
  globalElo: number;
  available: boolean;
}

export interface QueueStatus {
  pending: number;
  avgWaitSeconds: number;
  items: QueueItem[];
  experts: Expert[];
  matchesToday: number;
}

export interface Match {
  questionId: string;
  questionTitle: string;
  expertUsername: string;
  language: string;
  difficulty: Difficulty;
  bounty: number;
}

export interface EloReward {
  questionId: string;
  language: string;
  oldElo: number;
  newElo: number;
  eloDelta: number;
  bountyAwarded: number;
}

export interface RoomPresence {
  users: { userId: string; username: string }[];
  spectators: number;
}

/** Events the server pushes, by type. */
export interface LiveEvents {
  new_question: Question;
  new_answer: Answer;
  answer_accepted: { questionId: string };
  elo_update: EloReward;
  expert_matched: Match;
  expert_routed: Match;
  queue_update: null;
  notification: { kind: 'expert_found'; match: Match };
  room_presence: RoomPresence;
  code_edit: { code: string; author: string };
  sandbox_run: { result: ExecutionResult; author: string };
}
