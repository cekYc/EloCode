import { useMemo, useState } from 'react';
import { Code, CopyButton } from '../components/Code';
import NameChoices from '../components/NameChoices';
import { ErrorNotice, PageHeader } from '../components/States';
import { api, errorMessage } from '../lib/api';
import { plural } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import { restore } from '../lib/restore';
import { SAMPLES } from '../lib/samples';
import type { AnonymizeResult, NameChoices as Choices, NameMapping } from '../lib/types';

// The command line tool uses the same text for --note.
const NOTE = 'Some names in this code were replaced with placeholders such as func_N, Type_N or OrgN. Keep them exactly as they are in your answer.';

export default function MaskCode() {
  const [language, setLanguage] = useState('go');
  const [code, setCode] = useState(SAMPLES.go);
  const [allNames, setAllNames] = useState(true);
  const [words, setWords] = useState('');
  const [stripComments, setStripComments] = useState(false);
  const [output, setOutput] = useState<{ source: string; language: string; allNames: boolean; result: AnonymizeResult } | null>(null);
  const [choices, setChoices] = useState<Choices>({ keep: [], hide: [] });
  // Every replacement so far, so that several files of one project fit together.
  const [names, setNames] = useState<NameMapping[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const wordList = words.split(',').map((word) => word.trim()).filter(Boolean);
  const nothingToHide = !allNames && wordList.length === 0;

  const changeLanguage = (next: string) => {
    setLanguage(next);
    // Swap an untouched sample for the next one, but never replace someone's own code.
    if (!code.trim() || Object.values(SAMPLES).includes(code)) setCode(SAMPLES[next] ?? '');
  };

  const mask = async (nameChoices: Choices) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.anonymize(code, language, {
        redact_secrets: true, anonymize_names: allNames, strip_comments: stripComments, hide_words: wordList, known_names: names,
      }, nameChoices);
      setOutput({ source: code, language, allNames, result });
      setChoices(nameChoices);
      const known = new Set(names.map((n) => n.original));
      setNames([...names, ...(result.name_mappings ?? []).filter((n) => !known.has(n.original))]);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const result = output?.result;
  return (
    <div className="container stack">
      <div>
        <PageHeader title="Mask code" intro="Replace secrets and names before you paste code into an AI chat, then turn the answer back into your own names." />

        <div className="filters">
          <select className="input" aria-label="Language" value={language} onChange={(e) => changeLanguage(e.target.value)}>
            {LANGUAGES.map((l) => <option key={l} value={l}>{languageName(l)}</option>)}
          </select>
          <div className="segmented" role="group" aria-label="What to hide">
            <button aria-pressed={allNames} onClick={() => setAllNames(true)}>All my names</button>
            <button aria-pressed={!allNames} onClick={() => setAllNames(false)}>Only some words</button>
          </div>
          <input className="input word-list" value={words} onChange={(e) => setWords(e.target.value)} aria-label="Words to hide everywhere"
            placeholder={allNames ? 'Also hide: your company…' : 'Words to hide: your company…'} />
          <label className="checkbox">
            <input type="checkbox" checked={stripComments} onChange={(e) => setStripComments(e.target.checked)} /> Remove comments
          </label>
          <button className="button primary push" onClick={() => void mask(choices)} disabled={busy || !code.trim() || nothingToHide}>
            {busy ? 'Masking…' : 'Mask code'}
          </button>
        </div>
        <p className="muted small mode-hint">
          {allNames
            ? 'Hides the most. The AI only sees what the code does, so its answers can be less precise.'
            : 'Hides secrets and the words you list, also inside longer names. The AI understands more, but your other names stay visible.'}
        </p>
        <ErrorNotice message={error} />

        <div className="panes">
          <section className="panel">
            <div className="panel-header"><h2>Your code</h2></div>
            <textarea className="input code-input" aria-label="Your code" value={code} onChange={(e) => setCode(e.target.value)}
              spellCheck={false} placeholder="Paste some code" />
          </section>
          <section className="panel">
            <div className="panel-header">
              <h2>What the AI sees</h2>
              {result && (
                <>
                  <span className="muted small">{plural(result.secrets_redacted, 'secret')}, {plural(result.identifiers_anonymized, 'name')}</span>
                  <span className="push"><CopyButton text={`${NOTE}\n\n${result.anonymized_code}`} label="Copy for the AI" wide /></span>
                </>
              )}
            </div>
            {output && result
              ? <Code code={result.anonymized_code} language={output.language} compareWith={output.source} />
              : <div className="empty"><p>The masked version appears here. Changed lines are highlighted.</p></div>}
            {result && !output.allNames && result.visible_names.length > 0 && (
              <p className="notice">Your words are also part of these names, which were left alone: {result.visible_names.join(', ')}. Add the whole name to hide it.</p>
            )}
          </section>
        </div>

        {result && output.allNames && (
          <section className="panel names-panel" aria-label="Names">
            <NameChoices result={result} choices={choices} onChange={(next) => void mask(next)} />
          </section>
        )}
      </div>

      <Restore names={names} onForget={() => { setNames([]); setOutput(null); setChoices({ keep: [], hide: [] }); }} />

      <p className="muted small">
        Your code is sent to this EloCode server to be masked and is not stored. The list of names stays in this tab and is gone when you close it.
        If code may not leave your computer, use the <code>elocode-mask</code> command, which works offline.
      </p>
    </div>
  );
}

function Restore({ names, onForget }: { names: NameMapping[]; onForget: () => void }) {
  const [answer, setAnswer] = useState('');
  const restored = useMemo(() => restore(answer, names), [answer, names]);

  return (
    <section>
      <div className="section-title">
        <h2>Restore the answer</h2>
        {names.length > 0 && (
          <span className="muted small push row">
            {plural(names.length, 'name')} remembered <button className="button compact" onClick={onForget}>Forget them</button>
          </span>
        )}
      </div>
      <div className="panes short">
        <section className="panel">
          <div className="panel-header"><h3>The AI's answer</h3></div>
          <textarea className="input code-input" aria-label="The AI's answer" value={answer} onChange={(e) => setAnswer(e.target.value)}
            spellCheck={false} disabled={names.length === 0} placeholder={names.length ? 'Paste the whole answer, text and code' : 'Mask some code first'} />
        </section>
        <section className="panel">
          <div className="panel-header">
            <h3>With your names</h3>
            {answer && <span className="push"><CopyButton text={restored.text} label="Copy" wide /></span>}
          </div>
          {answer ? <pre className="output" tabIndex={0}>{restored.text}</pre> : <div className="empty"><p>This happens in your browser. The answer is not sent anywhere.</p></div>}
          {restored.unknown.length > 0 && (
            <p className="notice">Not one of your names, so left as it is: {restored.unknown.join(', ')}</p>
          )}
        </section>
      </div>
    </section>
  );
}
