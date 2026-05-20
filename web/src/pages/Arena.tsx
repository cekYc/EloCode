import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, type Question } from '../lib/api';
import { Eye, MessageSquare, Zap, Clock, Filter, ChevronDown } from 'lucide-react';
import './Arena.css';

const LANGUAGES = ['all', 'rust', 'go', 'c++', 'python', 'typescript', 'javascript', 'java', 'c'];
const DIFFICULTIES: Record<string, { label: string; color: string }> = {
  easy: { label: 'Easy', color: 'var(--accent-success)' },
  medium: { label: 'Medium', color: 'var(--accent-warning)' },
  hard: { label: 'Hard', color: 'var(--accent-danger)' },
  expert: { label: 'Expert', color: 'var(--accent-primary)' },
};

export default function Arena() {
  const [questions, setQuestions] = useState<Question[]>([]);
  const [lang, setLang] = useState('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    api.getQuestions({ language: lang === 'all' ? '' : lang })
      .then(res => setQuestions(res.data || []))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [lang]);

  const timeAgo = (date: string) => {
    const s = Math.floor((Date.now() - new Date(date).getTime()) / 1000);
    if (s < 60) return `${s}s ago`;
    if (s < 3600) return `${Math.floor(s / 60)}m ago`;
    if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
    return `${Math.floor(s / 86400)}d ago`;
  };

  return (
    <div className="arena-page">
      <div className="container">
        <div className="arena-header">
          <div>
            <h1 className="arena-title">⚔️ The Arena</h1>
            <p className="arena-subtitle">Active challenges waiting for expert solutions</p>
          </div>
          <Link to="/arena/new" className="btn btn-primary">
            <Zap size={18} /> Push Challenge
          </Link>
        </div>

        {/* Language Filter */}
        <div className="arena-filters">
          {LANGUAGES.map(l => (
            <button key={l} className={`filter-chip ${lang === l ? 'active' : ''}`} onClick={() => setLang(l)}>
              {l === 'all' ? 'All Languages' : l.toUpperCase()}
            </button>
          ))}
        </div>

        {/* Questions List */}
        <div className="questions-list">
          {loading ? (
            <div className="arena-loading">
              {[1, 2, 3].map(i => <div key={i} className="skeleton-card" />)}
            </div>
          ) : questions.length === 0 ? (
            <div className="arena-empty glass-card">
              <p>No challenges found. Be the first to push one!</p>
            </div>
          ) : (
            questions.map((q, i) => (
              <Link to={`/arena/${q.id}`} key={q.id} className="question-card glass-card animate-fade-in" style={{ animationDelay: `${i * 0.05}s` }}>
                <div className="q-left">
                  <div className="q-status-dot" data-status={q.status} />
                  <div className="q-content">
                    <h3 className="q-title">{q.title}</h3>
                    <div className="q-meta">
                      <span className="q-author">
                        {q.author && <img src={q.author.avatarUrl} className="q-author-avatar" alt="" />}
                        {q.author?.username || 'anon'}
                      </span>
                      <span className="q-time"><Clock size={13} /> {timeAgo(q.createdAt)}</span>
                      <span className="q-views"><Eye size={13} /> {q.viewCount}</span>
                      <span className="q-answers"><MessageSquare size={13} /> {q.answerCount}</span>
                    </div>
                    <div className="q-tags">
                      <span className="badge badge-cyan">{q.language}</span>
                      {q.tags?.slice(0, 3).map(t => <span key={t} className="badge">{t}</span>)}
                    </div>
                  </div>
                </div>
                <div className="q-right">
                  <div className="q-difficulty" style={{ color: DIFFICULTIES[q.difficulty]?.color }}>
                    {DIFFICULTIES[q.difficulty]?.label || q.difficulty}
                  </div>
                  {q.bounty > 0 && (
                    <div className="q-bounty">
                      <Zap size={14} /> {q.bounty}
                    </div>
                  )}
                  <div className="q-min-elo">
                    {q.minElo > 0 ? `${q.minElo}+ Elo` : 'Open'}
                  </div>
                </div>
              </Link>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
