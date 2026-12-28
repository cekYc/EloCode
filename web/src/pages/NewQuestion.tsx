import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Code } from '../components/Code';
import NameChoices from '../components/NameChoices';
import { Empty, ErrorNotice, Loading, PageHeader } from '../components/States';
import { useAuth } from '../hooks/useAuth';
import { api, errorMessage } from '../lib/api';
import { number, plural } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import type { AnonymizeResult, NameChoices as Choices } from '../lib/types';

const OPTIONS = { anonymize_names: true, redact_secrets: true, strip_comments: false };

export default function NewQuestion() {
  const { user, loading, refresh } = useAuth();
  const navigate = useNavigate();
  const [form, setForm] = useState({ title: '', description: '', code: '', language: 'go', tags: '', bounty: '' });
  const [choices, setChoices] = useState<Choices>({ keep: [], hide: [] });
  const [preview, setPreview] = useState<{ code: string; language: string; result: AnonymizeResult } | null>(null);
  const [busy, setBusy] = useState<'' | 'preview' | 'submit'>('');
  const [error, setError] = useState('');

  if (loading) return <Loading />;
  if (!user) {
    return (
      <Empty title="Sign in to ask a question">
        <p>You need an account so the bounty and the answers can find you.</p>
        <div className="row">
          <Link to="/login" state={{ from: '/arena/new' }} className="button primary">Sign in</Link>
          <Link to="/register" state={{ from: '/arena/new' }} className="button">Create account</Link>
        </div>
      </Empty>
    );
  }

  const field = (name: keyof typeof form) => ({
    value: form[name],
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) =>
      setForm({ ...form, [name]: e.target.value }),
  });

  const run = async (kind: 'preview' | 'submit', action: () => Promise<void>) => {
    setBusy(kind);
    setError('');
    try {
      await action();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy('');
    }
  };

  const { code, language } = form;
  const previewed = preview?.code === code && preview.language === language;

  const showPreview = (names: Choices) => run('preview', async () => {
    setPreview({ code, language, result: await api.anonymize(code, language, OPTIONS, names) });
    setChoices(names);
  });

  // Nothing is posted before its author has seen what others will see.
  const submit = (event: React.FormEvent) => {
    event.preventDefault();
    if (!previewed) {
      void showPreview(choices);
      return;
    }
    void run('submit', async () => {
      const question = await api.createQuestion({
        ...form,
        keepNames: choices.keep,
        hideNames: choices.hide,
        tags: form.tags.split(',').map((tag) => tag.trim()).filter(Boolean),
        bounty: Number(form.bounty) || 0,
      });
      void refresh(); // the bounty has left the balance
      navigate(`/arena/${question.id}`);
    });
  };

  return (
    <div className="container">
      <PageHeader title="Ask a question" intro="Share only the part that matters. Secrets and names are masked before anyone else can see your code." />
      <div className="panes">
        <form className="stack" onSubmit={submit}>
          <label className="field">
            <span>Title</span>
            <input className="input" required maxLength={200} placeholder="Goroutines leak when the context is cancelled" {...field('title')} />
          </label>
          <label className="field">
            <span>What happens, and what did you try?</span>
            <textarea className="input" {...field('description')} />
          </label>
          <label className="field">
            <span>Code</span>
            <textarea className="input code-input" required spellCheck={false} {...field('code')} />
          </label>
          <div className="form-row">
            <label className="field">
              <span>Language</span>
              <select className="input" {...field('language')}>
                {LANGUAGES.map((l) => <option key={l} value={l}>{languageName(l)}</option>)}
              </select>
            </label>
            <label className="field">
              <span>Bounty</span>
              <input className="input" type="number" placeholder="0" min={0} max={user.tokens} {...field('bounty')} />
              <span className="muted small">You have {number(user.tokens)} tokens</span>
            </label>
          </div>
          <label className="field">
            <span>Tags</span>
            <input className="input" placeholder="concurrency, context" {...field('tags')} />
            <span className="muted small">Separate with commas. The difficulty is worked out from your code.</span>
          </label>
          <ErrorNotice message={error} />
          <div className="row">
            <button className="button primary" disabled={!!busy}>
              {busy === 'submit' ? 'Posting…' : busy === 'preview' ? 'Masking…' : previewed ? 'Post question' : 'Check what others will see'}
            </button>
            {preview && !previewed && !busy && <span className="muted small">The code changed since the preview.</span>}
          </div>
        </form>

        <section className="panel" aria-label="Preview">
          <div className="panel-header">
            <h2>What others will see</h2>
            {preview && (
              <span className="muted small push">
                {plural(preview.result.secrets_redacted, 'secret')}, {plural(preview.result.identifiers_anonymized, 'name')} masked
              </span>
            )}
          </div>
          {preview
            ? <Code code={preview.result.anonymized_code} language={preview.language} compareWith={preview.code} />
            : <div className="empty"><p>The masked code appears here before anything is posted.</p></div>}
          {preview && previewed && <NameChoices result={preview.result} choices={choices} onChange={(names) => void showPreview(names)} />}
        </section>
      </div>
    </div>
  );
}
