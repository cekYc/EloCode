import { useEffect, useMemo, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { highlightLines } from '../lib/highlight';

interface CodeProps {
  code: string;
  language: string;
  /** When given, lines that differ from this version are marked. */
  compareWith?: string;
}

export function Code({ code, language, compareWith }: CodeProps) {
  const lines = useMemo(() => highlightLines(code, language), [code, language]);
  const changed = useMemo(() => {
    const before = compareWith?.split('\n');
    return code.split('\n').map((line, i) => before !== undefined && line !== before[i]);
  }, [code, compareWith]);

  return (
    // Focusable, so it can be scrolled with the keyboard.
    <pre className="code" tabIndex={0} aria-label="Code">
      <code>
        {lines.map((html, i) => (
          <span key={i} className={`code-line ${changed[i] ? 'changed' : ''}`} dangerouslySetInnerHTML={{ __html: `${html}\n` }} />
        ))}
      </code>
    </pre>
  );
}

/** An icon, or with `wide` a button that also shows its label. */
export function CopyButton({ text, label = 'Copy code', wide = false }: { text: string; label?: string; wide?: boolean }) {
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timer);
  }, [copied]);

  return (
    <button type="button" className={wide ? 'button compact' : 'icon-button'} title={label} aria-label={copied ? 'Copied' : label}
      onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true))}>
      {copied ? <Check size={wide ? 16 : 18} /> : <Copy size={wide ? 16 : 18} />}
      {wide && (copied ? 'Copied' : label)}
    </button>
  );
}
