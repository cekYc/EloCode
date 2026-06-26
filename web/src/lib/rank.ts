// Frontend mirror of the backend rank bands (models.RankFor). Used to derive a
// tier / division / label / color for any Elo (e.g. per-language ratings that
// the API doesn't pre-compute).

export interface RankInfo {
  tier: string;
  division: number; // 1=I (highest) … 3=III; 0 for Legend
  label: string; // e.g. "Curious II"
  colorVar: string; // CSS var for the tier color
}

const BANDS: { tier: string; lo: number; hi: number; colorVar: string }[] = [
  { tier: 'Beginner', lo: 500, hi: 1000, colorVar: 'var(--rank-beginner)' },
  { tier: 'Curious', lo: 1000, hi: 1300, colorVar: 'var(--rank-curious)' },
  { tier: 'Participant', lo: 1300, hi: 1700, colorVar: 'var(--rank-participant)' },
  { tier: 'Developer', lo: 1700, hi: 2200, colorVar: 'var(--rank-developer)' },
  { tier: 'Senior', lo: 2200, hi: 2800, colorVar: 'var(--rank-senior)' },
];

const ROMAN: Record<number, string> = { 1: 'I', 2: 'II', 3: 'III' };

export function rankFor(elo: number): RankInfo {
  for (const b of BANDS) {
    if (elo < b.hi) {
      const third = (b.hi - b.lo) / 3;
      const pos = elo - b.lo;
      const division = pos >= 2 * third ? 1 : pos >= third ? 2 : 3;
      return { tier: b.tier, division, label: `${b.tier} ${ROMAN[division]}`, colorVar: b.colorVar };
    }
  }
  return { tier: 'Legend', division: 0, label: 'Legend', colorVar: 'var(--rank-legend)' };
}

// rankClass returns the CSS color class for a tier name, e.g. "rank-curious".
export function rankClass(tier: string): string {
  return `rank-${tier.toLowerCase()}`;
}
