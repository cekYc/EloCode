import { Link } from 'react-router-dom';
import { Coins } from 'lucide-react';
import { number } from '../lib/format';
import { languageName } from '../lib/languages';
import { tierClass } from '../lib/rank';
import type { Difficulty, QuestionStatus, User } from '../lib/types';

/** Initials on a color derived from the name. Drawn locally: no name leaves the browser. */
export function Avatar({ name, size = 24 }: { name: string; size?: number }) {
  let hash = 0;
  for (const char of name) hash = (hash * 31 + char.codePointAt(0)!) % 360;
  const words = name.split(/[\s_.-]+/).filter(Boolean);
  const initials = (words.length > 1 ? words[0][0] + words[1][0] : name.slice(0, 2)).toUpperCase();
  return (
    <span className="avatar" aria-hidden style={{ width: size, height: size, fontSize: size * 0.4, background: `oklch(0.5 0.13 ${hash})` }}>
      {initials}
    </span>
  );
}

export function Person({ user, size }: { user?: User; size?: number }) {
  if (!user) return <span className="muted">Deleted account</span>;
  return (
    <Link to={`/profile/${user.id}`} className="person">
      <Avatar name={user.username} size={size} /> {user.username}
    </Link>
  );
}

export function Rank({ label }: { label: string }) {
  return <span className={`rank ${tierClass(label)}`}>{label}</span>;
}

export function Bounty({ amount }: { amount: number }) {
  return <span className="bounty"><Coins size={16} aria-hidden /> {number(amount)}<span className="visually-hidden"> tokens</span></span>;
}

export function DifficultyBadge({ level }: { level: Difficulty }) {
  return <span className={`badge ${level}`}>{level.charAt(0).toUpperCase() + level.slice(1)}</span>;
}

export function LanguageBadge({ language }: { language: string }) {
  return <span className="badge">{languageName(language)}</span>;
}

export function StatusBadge({ status }: { status: QuestionStatus }) {
  const kind = status === 'solved' ? 'success' : status === 'open' ? 'accent' : '';
  return <span className={`badge ${kind}`}>{status.charAt(0).toUpperCase() + status.slice(1)}</span>;
}
