import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { api, type Question, type Answer } from '../lib/api';
import { useAuth } from '../hooks/useAuth';
import { Eye, Clock, Zap, Check, ThumbsUp, ThumbsDown, Send } from 'lucide-react';
import './QuestionDetail.css';

export default function QuestionDetail() {
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();
  const [question, setQuestion] = useState<Question | null>(null);
  const [loading, setLoading] = useState(true);
  const [answerCode, setAnswerCode] = useState('');
  const [answerExpl, setAnswerExpl] = useState('');
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!id) return;
    api.getQuestion(id).then(setQuestion).catch(() => {}).finally(() => setLoading(false));
  }, [id]);

  const submitAnswer = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!id || (!answerCode && !answerExpl)) return;
    setSubmitting(true);
    try {
      await api.createAnswer(id, { code: answerCode, explanation: answerExpl });
      const updated = await api.getQuestion(id);
      setQuestion(updated);
      setAnswerCode('');
      setAnswerExpl('');
    } catch {}
    setSubmitting(false);
  };

  const handleAccept = async (answerId: string) => {
    try {
      await api.acceptAnswer(answerId);
      if (id) { const u = await api.getQuestion(id); setQuestion(u); }
    } catch {}
  };

  const handleVote = async (answerId: string, type: 'up' | 'down') => {
    try {
      await api.voteAnswer(answerId, type);
      if (id) { const u = await api.getQuestion(id); setQuestion(u); }
    } catch {}
  };

  if (loading) return <div className="container qd-loading">Loading challenge...</div>;
  if (!question) return <div className="container qd-loading">Challenge not found</div>;

  const timeAgo = (d: string) => {
    const s = Math.floor((Date.now() - new Date(d).getTime()) / 1000);
    if (s < 3600) return `${Math.floor(s/60)}m ago`;
    if (s < 86400) return `${Math.floor(s/3600)}h ago`;
    return `${Math.floor(s/86400)}d ago`;
  };

  return (
    <div className="qd-page">
      <div className="container">
        <div className="qd-header glass-card animate-fade-in">
          <div className="qd-status-row">
            <span className={`badge ${question.status === 'solved' ? 'badge-success' : ''}`}>{question.status.toUpperCase()}</span>
            <span className="badge badge-cyan">{question.language}</span>
            {question.bounty > 0 && <span className="badge badge-warning"><Zap size={12} /> {question.bounty} bounty</span>}
          </div>
          <h1 className="qd-title">{question.title}</h1>
          <div className="qd-meta">
            {question.author && (
              <span className="qd-author">
                <img src={question.author.avatarUrl} className="qd-author-avatar" alt="" />
                {question.author.username}
              </span>
            )}
            <span><Clock size={14} /> {timeAgo(question.createdAt)}</span>
            <span><Eye size={14} /> {question.viewCount} views</span>
          </div>
          {question.description && <p className="qd-desc">{question.description}</p>}
          <div className="qd-tags">{question.tags?.map(t => <span key={t} className="badge">{t}</span>)}</div>
        </div>

        {/* Code Block */}
        <div className="qd-code-section glass-card animate-fade-in stagger-1">
          <div className="qd-code-header">
            <span>Source Code</span>
            <span className="qd-code-lang">{question.language}</span>
          </div>
          <pre className="code-block">{question.code}</pre>
        </div>

        {/* Answers */}
        <div className="qd-answers animate-fade-in stagger-2">
          <h2 className="qd-answers-title">{question.answers?.length || 0} Solutions</h2>
          {question.answers?.map((a) => (
            <div key={a.id} className={`qd-answer glass-card ${a.isAccepted ? 'qd-accepted' : ''}`}>
              <div className="qd-answer-header">
                <div className="qd-answer-author">
                  {a.author && <img src={a.author.avatarUrl} className="qd-author-avatar" alt="" />}
                  <span className="qd-answer-username">{a.author?.username || 'anon'}</span>
                  {a.author && <span className={`rank-${a.author.rank.toLowerCase()}`} style={{fontSize:'0.75rem',fontWeight:700}}>{a.author.globalElo} Elo</span>}
                </div>
                <div className="qd-answer-actions">
                  <button className="btn btn-ghost btn-sm" onClick={() => handleVote(a.id, 'up')}><ThumbsUp size={14} /> {a.upvotes}</button>
                  <button className="btn btn-ghost btn-sm" onClick={() => handleVote(a.id, 'down')}><ThumbsDown size={14} /> {a.downvotes}</button>
                  {user?.id === question.authorId && !a.isAccepted && (
                    <button className="btn btn-primary btn-sm" onClick={() => handleAccept(a.id)}><Check size={14} /> Accept</button>
                  )}
                  {a.isAccepted && <span className="badge badge-success"><Check size={12} /> Accepted</span>}
                </div>
              </div>
              {a.code && <pre className="code-block">{a.code}</pre>}
              {a.explanation && <p className="qd-answer-expl">{a.explanation}</p>}
            </div>
          ))}
        </div>

        {/* Submit Answer */}
        {user && question.status === 'open' && (
          <form onSubmit={submitAnswer} className="qd-submit glass-card animate-fade-in stagger-3">
            <h3>Submit Your Solution</h3>
            <textarea className="input" placeholder="Your code fix..." value={answerCode} onChange={e => setAnswerCode(e.target.value)} style={{ fontFamily: "'JetBrains Mono', monospace", minHeight: '120px' }} />
            <textarea className="input" placeholder="Explanation (optional)" value={answerExpl} onChange={e => setAnswerExpl(e.target.value)} style={{ minHeight: '80px' }} />
            <button className="btn btn-primary" disabled={submitting}><Send size={16} /> {submitting ? 'Submitting...' : 'Submit Solution'}</button>
          </form>
        )}
      </div>
    </div>
  );
}
