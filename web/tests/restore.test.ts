import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { restore } from '../src/lib/restore.ts';

const cases = JSON.parse(readFileSync(new URL('../../anonymizer/tests/fixtures/restore.json', import.meta.url), 'utf8'));

for (const { names, text, restored, unknown } of cases) {
  test(text, () => assert.deepEqual(restore(text, names), { text: restored, unknown }));
}
