import { useState } from 'react';
import { Code, CopyButton } from '../components/Code';
import NameChoices from '../components/NameChoices';
import { ErrorNotice, PageHeader } from '../components/States';
import { api, errorMessage } from '../lib/api';
import { plural } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import { SAMPLES } from '../lib/samples';
import type { AnonymizeOptions, AnonymizeResult, NameChoices as Choices } from '../lib/types';

const OPTIONS: { key: keyof AnonymizeOptions; label: string }[] = [
  { key: 'redact_secrets', label: 'Redact secrets' },
  { key: 'anonymize_names', label: 'Mask names' },
  { key: 'strip_comments', label: 'Remove comments' },
];

export default function Anonymizer() {
  const [language, setLanguage] = useState('go');
  const [code, setCode] = useState(SAMPLES.go);
  const [options, setOptions] = useState<AnonymizeOptions>({ redact_secrets: true, anonymize_names: true, strip_comments: false });
  const [output, setOutput] = useState<{ source: string; language: string; result: AnonymizeResult } | null>(null);
  const [choices, setChoices] = useState<Choices>({ keep: [], hide: [] });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const changeLanguage = (next: string) => {
    setLanguage(next);
    // Swap an untouched sample for the next one, but never replace someone's own code.
    if (!code.trim() || Object.values(SAMPLES).includes(code)) setCode(SAMPLES[next] ?? '');
  };

  const mask = async (names: Choices) => {
    setBusy(true);
    setError('');
    try {
      setOutput({ source: code, language, result: await api.anonymize(code, language, options, names) });
      setChoices(names);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const result = output?.result;
  return (
    <div className="container">
      <PageHeader title="Anonymizer" intro="See what your code looks like once secrets and names are masked. Nothing you enter here is stored or shared." />

      <div className="filters">
        <select className="input" aria-label="Language" value={language} onChange={(e) => changeLanguage(e.target.value)}>
          {LANGUAGES.map((l) => <option key={l} value={l}>{languageName(l)}</option>)}
        </select>
        {OPTIONS.map(({ key, label }) => (
          <label key={key} className="checkbox">
            <input type="checkbox" checked={options[key]} onChange={(e) => setOptions({ ...options, [key]: e.target.checked })} /> {label}
          </label>
        ))}
        <button className="button primary push" onClick={() => void mask(choices)} disabled={busy || !code.trim()}>{busy ? 'Masking…' : 'Mask code'}</button>
      </div>
      <ErrorNotice message={error} />

      <div className="panes" style={{ marginTop: 16 }}>
        <section className="panel">
          <div className="panel-header"><h2>Your code</h2></div>
          <textarea className="input code-input" aria-label="Your code" value={code} onChange={(e) => setCode(e.target.value)}
            spellCheck={false} placeholder="Paste some code" />
        </section>
        <section className="panel">
          <div className="panel-header">
            <h2>Masked</h2>
            {result && (
              <>
                <span className="muted small">{plural(result.secrets_redacted, 'secret')}, {plural(result.identifiers_anonymized, 'name')}</span>
                <span className="push"><CopyButton text={result.anonymized_code} /></span>
              </>
            )}
          </div>
          {output && result
            ? <Code code={result.anonymized_code} language={output.language} compareWith={output.source} />
            : <div className="empty"><p>The masked version appears here. Changed lines are highlighted.</p></div>}
          {result && options.anonymize_names && <NameChoices result={result} choices={choices} onChange={(names) => void mask(names)} />}
        </section>
      </div>
      {result && result.secret_categories.length > 0 && (
        <p className="row" style={{ marginTop: 16 }}>
          Found: {result.secret_categories.map((c) => <span key={c} className="badge warning">{c.replaceAll('_', ' ')}</span>)}
        </p>
      )}
    </div>
  );
}
