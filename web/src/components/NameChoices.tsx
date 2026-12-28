import { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import type { AnonymizeResult, NameChoices as Choices } from '../lib/types';

interface NameChoicesProps {
  result: AnonymizeResult;
  choices: Choices;
  onChange: (choices: Choices) => void;
}

/** Lets people correct what was masked: hide names that stayed, or show masked ones. */
export default function NameChoices({ result, choices, onChange }: NameChoicesProps) {
  const [word, setWord] = useState('');
  const { keep, hide } = choices;
  const without = (list: string[], name: string) => list.filter((n) => n !== name);
  const readable = [...new Set([...result.visible_names, ...keep])];
  // Parts of names (Org1) are chosen with the list of words instead.
  const masked = (result.name_mappings ?? []).filter((m) => !/^org\d+$/i.test(m.anonymized));
  const isMasked = new Set(masked.map((m) => m.original));

  const hideName = (name: string) =>
    onChange(keep.includes(name) ? { keep: without(keep, name), hide } : { keep, hide: [...hide, name] });
  const showName = (name: string) =>
    onChange(hide.includes(name) ? { keep, hide: without(hide, name) } : { keep: [...keep, name], hide });

  const addWord = (event: React.FormEvent) => {
    event.preventDefault();
    const name = word.trim();
    if (name && !hide.includes(name)) onChange({ keep: without(keep, name), hide: [...hide, name] });
    setWord('');
  };

  return (
    <div className="name-choices">
      <section>
        <h3>Still readable</h3>
        {readable.length > 0 ? (
          <>
            <p className="muted small">These may be library names or your own. Click any that give something away to hide them.</p>
            <ul className="chips">
              {readable.map((name) => (
                <li key={name}>
                  <button type="button" className="name-chip warning" onClick={() => hideName(name)} title={`Hide ${name}`}>
                    <EyeOff size={14} aria-hidden /> {name}{isMasked.has(name) && ' (in text)'}
                  </button>
                </li>
              ))}
            </ul>
          </>
        ) : <p className="muted small">Nothing doubtful. Everything we left readable belongs to the language or a known library.</p>}
      </section>

      {masked.length > 0 && (
        <section>
          <h3>Masked</h3>
          <p className="muted small">Only you see this list. Click a name to leave it readable, for example a public library.</p>
          <ul className="chips scroll">
            {masked.map(({ original, anonymized }) => (
              <li key={original}>
                <button type="button" className="name-chip" onClick={() => showName(original)} title={`Show ${original}, now ${anonymized}`}>
                  <Eye size={14} aria-hidden /> {original}
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}

      <form className="row" onSubmit={addWord}>
        <input className="input" value={word} onChange={(e) => setWord(e.target.value)} aria-label="Hide another word" placeholder="Hide another word, such as your company" />
        <button className="button" disabled={!word.trim()}>Hide</button>
      </form>
    </div>
  );
}
