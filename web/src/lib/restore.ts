// Turns an answer about masked code back into your own names, without sending the
// answer or the names anywhere. anonymizer/src/restore.rs does the same for the command
// line; both are checked against anonymizer/tests/fixtures/restore.json.

import type { NameMapping } from './types';

export interface Restored {
  text: string;
  /** Placeholders that stand for nothing: the AI may have made them up. */
  unknown: string[];
}

const NAME = /[\p{L}\p{N}_]+/gu;
const PLACEHOLDER = /(org|Org|ORG)([0-9]+)/g;
const MADE_UP = /^_*(?:[Ff]unc|[Tt]ype|[Vv]ar|[Aa]rg|[Ff]ield|[Vv]ariant|[Pp]kg|[Pp]ath|[Hh]idden|CONST)_[0-9]+$/;

export function restore(text: string, names: NameMapping[]): Restored {
  const originals = new Map(names.map((n) => [n.anonymized, n.original]));
  const unknown = new Set<string>();
  const restored = text.replace(NAME, (name) => {
    const original = originals.get(name);
    if (original !== undefined) return original;
    if (MADE_UP.test(name)) {
      unknown.add(name);
      return name;
    }
    return restoreWords(name, originals);
  });
  return { text: restored, unknown: [...unknown] };
}

/** `validateOrg1Refund` becomes `validateAcmeRefund`, even if the AI came up with that name. */
function restoreWords(name: string, originals: Map<string, string>): string {
  return name.replace(PLACEHOLDER, (found: string, spelling: string, number: string, start: number) => {
    const before = name.slice(0, start);
    const insideWord = (spelling === 'org' && /\p{L}$/u.test(before)) || (spelling === 'ORG' && /\p{Lu}$/u.test(before));
    if (insideWord) return found;
    const original = originals.get(found);
    if (original !== undefined) return original;
    const other = ['org', 'Org', 'ORG'].map((p) => originals.get(p + number)).find((word) => word !== undefined);
    if (other === undefined) return found;
    if (spelling === 'ORG') return other.toUpperCase();
    const lower = other.toLowerCase();
    return spelling === 'org' ? lower : lower.charAt(0).toUpperCase() + lower.slice(1);
  });
}
