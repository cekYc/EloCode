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

export function CopyButton({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timer);
  }, [copied]);

  return (
    <button className="icon-button" title="Copy code" aria-label={copied ? 'Copied' : 'Copy code'}
      onClick={() => void navigator.clipboard.writeText(text).then(() => setCopied(true))}>
      {copied ? <Check size={18} /> : <Copy size={18} />}
    </button>
  );
}
