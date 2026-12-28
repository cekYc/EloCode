// Mirrors the rank bands in backend/internal/models/rank.go, for ratings the API
// sends without a rank (one per language).

export const RANKS = [
  { tier: 'Beginner', from: 0 },
  { tier: 'Curious', from: 1000 },
  { tier: 'Participant', from: 1300 },
  { tier: 'Developer', from: 1700 },
  { tier: 'Senior', from: 2200 },
  { tier: 'Legend', from: 2800 },
];

const BEGINNER_DIVISIONS_FROM = 500;

/** The full rank for a rating, such as "Curious II". Legend has no divisions. */
export function rankLabel(elo: number): string {
  const index = RANKS.findLastIndex((rank) => elo >= rank.from);
  const { tier, from } = RANKS[Math.max(0, index)];
  const next = RANKS[Math.max(0, index) + 1];
  if (!next) return tier;
  const start = from || BEGINNER_DIVISIONS_FROM;
  const third = Math.floor((next.from - start) / 3);
  const position = elo - start;
  return `${tier} ${position >= 2 * third ? 'I' : position >= third ? 'II' : 'III'}`;
}

export function tierClass(label: string): string {
  return `rank-${label.split(' ')[0].toLowerCase()}`;
}
