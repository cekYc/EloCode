import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { api, type AnonymizeResult } from '../lib/api';
import { useAuth } from '../hooks/useAuth';
import { Zap, Shield, Send, AlertTriangle, Lock } from 'lucide-react';
import './CreateQuestion.css';

const LANGUAGES = ['go', 'rust', 'python', 'javascript', 'typescript', 'c++', 'java', 'c'];
const DIFFICULTIES = ['easy', 'medium', 'hard', 'expert'];

export default function CreateQuestion() {
  const { user } = useAuth();
  const navigate = useNavigate();

  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [code, setCode] = useState('');
  const [language, setLanguage] = useState('go');
  const [difficulty, setDifficulty] = useState('medium');
  const [tags, setTags] = useState('');
  const [bounty, setBounty] = useState(0);

  const [preview, setPreview] = useState<AnonymizeResult | null>(null);
  const [previewing, setPreviewing] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  // The create endpoint is protected — guard the page for signed-out users.
  if (!user) {
    return (
      <div className="container cq-guard">
        <div className="glass-card cq-guard-card">
          <Lock size={40} />
          <h2>Login required</h2>
          <p>You need an account to push a challenge to the Arena.</p>
          <div className="cq-guard-actions">
            <Link to="/login" className="btn btn-primary">Login</Link>
            <Link to="/register" className="btn btn-ghost">Register</Link>
          </div>
        </div>
      </div>
    );
  }

  const handlePreview = async () => {
    if (!code.trim()) return;
    setPreviewing(true);
    setError('');
    try {
      const res = await api.anonymize({ code, language, anonymize_names: true, redact_secrets: true, strip_comments: false });
      setPreview(res);
    } catch (err: any) {
      setError(err.message || 'Anonymizer service unavailable');
    } finally {
      setPreviewing(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !code.trim() || !language) {
      setError('Title, code, and language are required.');
      return;
    }
    setSubmitting(true);
    setError('');
    try {
      const q = await api.createQuestion({
        title: title.trim(),
        description: description.trim(),
        code,
        language,
        tags: tags.split(',').map(t => t.trim()).filter(Boolean),
        difficulty,
        bounty: Number(bounty) || 0,
      });
      navigate(`/arena/${q.id}`);
    } catch (err: any) {
      setError(err.message || 'Failed to create challenge');
      setSubmitting(false);
    }
  };

  return (
    <div className="cq-page">
      <div className="container">
        <div className="cq-header">
          <h1 className="cq-title"><Zap size={26} /> Push a Challenge</h1>
          <p className="cq-subtitle">
            Share a focused problem. Your code is anonymized before anyone else sees it.
          </p>
        </div>

        {error && <div className="cq-error"><AlertTriangle size={16} /> {error}</div>}

        <form className="cq-layout" onSubmit={handleSubmit}>
          {/* Left: the form */}
          <div className="cq-panel glass-card">
            <label className="cq-field">
              <span className="cq-label">Title *</span>
              <input className="input" value={title} onChange={e => setTitle(e.target.value)}
                placeholder="e.g. Goroutine leak in worker pool" />
            </label>

            <label className="cq-field">
              <span className="cq-label">Description</span>
              <textarea className="input" value={description} onChange={e => setDescription(e.target.value)}
                placeholder="What's the symptom? What have you tried?" style={{ minHeight: 80 }} />
            </label>

            <div className="cq-row">
              <label className="cq-field">
                <span className="cq-label">Language *</span>
                <select className="input" value={language} onChange={e => setLanguage(e.target.value)}>
                  {LANGUAGES.map(l => <option key={l} value={l}>{l.toUpperCase()}</option>)}
                </select>
              </label>
              <label className="cq-field">
                <span className="cq-label">Difficulty</span>
                <select className="input" value={difficulty} onChange={e => setDifficulty(e.target.value)}>
                  {DIFFICULTIES.map(d => <option key={d} value={d}>{d[0].toUpperCase() + d.slice(1)}</option>)}
                </select>
              </label>
              <label className="cq-field cq-field-bounty">
                <span className="cq-label">Bounty</span>
                <input className="input" type="number" min={0} value={bounty}
                  onChange={e => setBounty(Number(e.target.value))} />
              </label>
            </div>

            <label className="cq-field">
              <span className="cq-label">Tags <span className="cq-hint">(comma separated)</span></span>
              <input className="input" value={tags} onChange={e => setTags(e.target.value)}
                placeholder="concurrency, memory-leak" />
            </label>

            <label className="cq-field">
              <span className="cq-label">Code *</span>
              <textarea className="cq-editor" value={code} onChange={e => setCode(e.target.value)}
                spellCheck={false} placeholder="Paste the relevant code block..." />
            </label>

            <div className="cq-actions">
              <button type="button" className="btn btn-ghost" onClick={handlePreview} disabled={previewing || !code.trim()}>
                <Shield size={16} /> {previewing ? 'Anonymizing…' : 'Preview anonymized'}
              </button>
              <button type="submit" className="btn btn-primary" disabled={submitting}>
                <Send size={16} /> {submitting ? 'Pushing…' : 'Push to Arena'}
              </button>
            </div>
          </div>

          {/* Right: what reviewers will receive */}
          <div className="cq-panel glass-card cq-preview-panel">
            <div className="cq-preview-header">
              <span className="cq-code-title"><Shield size={15} /> What others will see</span>
              {preview && <span className="cq-code-lang">{language}</span>}
            </div>
            {preview ? (
              <>
                <pre className="code-block cq-preview-code">{preview.anonymized_code}</pre>
                <div className="cq-preview-stats">
                  <span className="badge badge-warning">🔒 {preview.secrets_redacted} secrets</span>
                  <span className="badge">🎭 {preview.identifiers_anonymized} names</span>
                  {preview.secret_categories.map(c => (
                    <span key={c} className="badge">{c.replace(/_/g, ' ')}</span>
                  ))}
                </div>
              </>
            ) : (
              <div className="cq-preview-empty">
                <Shield size={40} />
                <p>
                  Click <strong>Preview anonymized</strong> to see exactly what reviewers
                  receive — secrets redacted, identifiers masked, logic intact.
                </p>
              </div>
            )}
          </div>
        </form>
      </div>
    </div>
  );
}
