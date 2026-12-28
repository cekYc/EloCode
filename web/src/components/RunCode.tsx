import { useState } from 'react';
import { Play, X } from 'lucide-react';
import { useAuth } from '../hooks/useAuth';
import { api, errorMessage } from '../lib/api';
import { plural } from '../lib/format';
import type { ExecutionResult } from '../lib/types';
import { ErrorNotice } from './States';

/** Runs code on the server and keeps the latest result. */
export function useRunner(language: string, enabled: boolean, onResult?: (result: ExecutionResult) => void) {
  const { user } = useAuth();
  const [running, setRunning] = useState(false);
  const [result, setResult] = useState<ExecutionResult | null>(null);
  const [error, setError] = useState('');

  const clear = () => { setResult(null); setError(''); };
  const run = async (code: string) => {
    clear();
    setRunning(true);
    try {
      const output = await api.runCode(code, language);
      setResult(output);
      onResult?.(output);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setRunning(false);
    }
  };
  const blocked = !enabled ? 'Running code is turned off on this server' : !user ? 'Sign in to run code' : '';
  return { run, running, result, setResult, error, clear, blocked };
}

export type Runner = ReturnType<typeof useRunner>;

export function RunButton({ runner, code }: { runner: Runner; code: string }) {
  return (
    <button className="button compact" onClick={() => void runner.run(code)}
      disabled={runner.running || !!runner.blocked || !code} title={runner.blocked || 'Run this code'}>
      <Play size={15} aria-hidden /> {runner.running ? 'Running…' : 'Run'}
    </button>
  );
}

export function RunOutput({ runner }: { runner: Runner }) {
  const { result, error, clear } = runner;
  if (error) return <ErrorNotice message={error} />;
  if (!result) return null;
  const failed = result.exitCode !== 0 || !!result.error;
  const output = [result.stdout, result.stderr].filter(Boolean).join('\n');
  return (
    <section className="panel" aria-label="Program output">
      <div className="panel-header">
        <h3>Output</h3>
        <span className={`badge ${failed ? 'expert' : 'success'}`}>{result.error || (failed ? `Exit code ${result.exitCode}` : 'Finished')}</span>
        <span className="muted small tabular">{result.durationMs} ms</span>
        {result.secretsRedacted > 0 && <span className="badge warning">{plural(result.secretsRedacted, 'secret')} hidden</span>}
        <button className="icon-button push" onClick={clear} aria-label="Close output"><X size={18} /></button>
      </div>
      <pre className="output">{output || <span className="muted">The program printed nothing.</span>}</pre>
    </section>
  );
}
