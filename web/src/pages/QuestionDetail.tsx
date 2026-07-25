import { useEffect, useState, useRef } from 'react';
import { useParams } from 'react-router-dom';
import { api, WS_URL, type Question, type Answer, type ExecutionResult } from '../lib/api';
import { useAuth } from '../hooks/useAuth';
import { Eye, Clock, Zap, Check, ThumbsUp, ThumbsDown, Send, Shield, Lock, Play, Terminal, Users, Radio, AlertTriangle } from 'lucide-react';
import './QuestionDetail.css';

export default function QuestionDetail() {
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();
  const [question, setQuestion] = useState<Question | null>(null);
  const [loading, setLoading] = useState(true);
  const [answerCode, setAnswerCode] = useState('');
  const [answerExpl, setAnswerExpl] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [showAnon, setShowAnon] = useState(false);

  // Phase 4: Live Collaborative Arena & Sandbox Execution States
  const [isLiveArena, setIsLiveArena] = useState(false);
  const [liveCode, setLiveCode] = useState('');
  const [remoteAuthor, setRemoteAuthor] = useState<string | null>(null);
  const [livePeers, setLivePeers] = useState<string[]>([]);
  const [executing, setExecuting] = useState(false);
  const [execResult, setExecResult] = useState<ExecutionResult | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!id) return;
    api.getQuestion(id).then(q => {
      setQuestion(q);
      setLiveCode(q.anonymizedCode || q.code || '');
    }).catch(() => {}).finally(() => setLoading(false));
  }, [id]);

  // Handle Live Arena WebSocket rooms
  useEffect(() => {
    if (!isLiveArena || !id) {
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
      return;
    }

    const clientId = user?.id || `anon-${Math.random().toString(36).slice(2, 7)}`;
    const ws = new WebSocket(`${WS_URL}?userId=${encodeURIComponent(clientId)}`);
    wsRef.current = ws;

    ws.onopen = () => {
      ws.send(JSON.stringify({ type: 'room_join', roomId: id, payload: { user: user?.username || 'Gözlemci' } }));
      setLivePeers(prev => Array.from(new Set([...prev, user?.username || 'Gözlemci', 'EloCode Asker'])));
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.type === 'code_edit' && data.payload?.code !== undefined) {
          setLiveCode(data.payload.code);
          setRemoteAuthor(data.payload.author || 'Eşleşen Uzman');
          setTimeout(() => setRemoteAuthor(null), 4000);
        } else if (data.type === 'sandbox_run' && data.payload?.result) {
          setExecResult(data.payload.result);
        } else if (data.type === 'room_join' && data.payload?.user) {
          setLivePeers(prev => Array.from(new Set([...prev, data.payload.user])));
        }
      } catch {}
    };

    return () => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'room_leave', roomId: id, payload: { user: user?.username || 'Gözlemci' } }));
      }
      ws.close();
    };
  }, [isLiveArena, id, user]);

  const handleLiveCodeChange = (newText: string) => {
    setLiveCode(newText);
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN && id) {
      wsRef.current.send(JSON.stringify({
        type: 'code_edit',
        roomId: id,
        payload: { code: newText, author: user?.username || 'Anonim Uzman' }
      }));
    }
  };

  const runSandbox = async (codeToRun: string) => {
    if (!question) return;
    setExecuting(true);
    setExecResult(null);
    try {
      const res = await api.executeSandbox(codeToRun, question.language);
      setExecResult(res);
      if (isLiveArena && wsRef.current && wsRef.current.readyState === WebSocket.OPEN && id) {
        wsRef.current.send(JSON.stringify({ type: 'sandbox_run', roomId: id, payload: { result: res } }));
      }
    } catch (e: any) {
      setExecResult({ stdout: '', stderr: '', exitCode: 1, durationMs: 0, error: e.message || 'Execution service failed' });
    }
    setExecuting(false);
  };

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
            <button
              onClick={() => setIsLiveArena(!isLiveArena)}
              className={`btn btn-sm ${isLiveArena ? 'btn-live-active' : 'btn-ghost'}`}
              style={{ marginLeft: 'auto' }}
            >
              <Radio size={14} className={isLiveArena ? 'pulse-anim' : ''} />
              {isLiveArena ? '⚡ Canlı Odadan Ayrıl' : '💬 Canlı Ortak İnceleme Odasına Geç'}
            </button>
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
            {question.matchedExpert && (
              <span className="qd-matched-expert">
                <span className="badge badge-primary">Eşleşen Uzman: {question.matchedExpert.username}</span>
              </span>
            )}
            {question.matchedAt && (
              <span className="qd-matched-time"><Clock size={14} /> Eşleşme: {timeAgo(question.matchedAt)}</span>
            )}
          </div>
          {question.description && <p className="qd-desc">{question.description}</p>}
          <div className="qd-tags">{question.tags?.map(t => <span key={t} className="badge">{t}</span>)}</div>
        </div>

        {/* Live Collaborative Arena vs Standard Static Diff */}
        {isLiveArena ? (
          <div className="qd-live-studio glass-card animate-fade-in">
            <div className="qd-studio-header">
              <div className="qd-studio-title">
                <Radio size={16} className="text-cyan pulse-anim" />
                <span>Canlı Ortak İnceleme Arenası (Live Collaborative Studio)</span>
                <span className="badge badge-success"><Users size={12} /> {livePeers.length || 2} Çevrimiçi</span>
              </div>
              <div className="qd-studio-actions">
                {remoteAuthor && <span className="qd-remote-badge">⚡ {remoteAuthor} yazıyor...</span>}
                <button
                  className="btn btn-primary btn-sm"
                  onClick={() => runSandbox(liveCode)}
                  disabled={executing}
                >
                  <Play size={14} /> {executing ? 'Derleniyor...' : 'Canlı Çalıştır & Sızıntı Denetle'}
                </button>
              </div>
            </div>
            <div className="qd-studio-note">
              <Shield size={13} className="text-success" /> WebSocket Pair Sync devrede: İki tarafın kod değişiklikleri anlık eşzamanlanır.
            </div>
            <textarea
              className="qd-live-editor"
              value={liveCode}
              onChange={e => handleLiveCodeChange(e.target.value)}
              placeholder="Canlı inceleme kodu yazmaya veya düzenlemeye başlayın..."
              spellCheck={false}
            />
          </div>
        ) : (
          (() => {
            const isAuthor = user?.id === question.authorId;
            const anon = question.anonymizedCode || '';
            const codeToShow = isAuthor ? (showAnon ? anon : question.code) : anon;
            const viewingAnon = isAuthor ? showAnon : true;

            return (
              <div className="qd-code-section glass-card animate-fade-in stagger-1">
                <div className="qd-code-header">
                  <span className="qd-code-title">
                    {viewingAnon ? <Shield size={15} /> : <Eye size={15} />}
                    {viewingAnon ? 'Anonymized Code (What Reviewers See)' : 'Source Code (your original)'}
                  </span>
                  <div className="qd-code-header-right">
                    <button className="btn btn-sm btn-primary" onClick={() => runSandbox(codeToShow || '')} disabled={executing}>
                      <Play size={13} /> {executing ? 'Çalıştırılıyor...' : 'Sandbox ile Çalıştır'}
                    </button>
                    {isAuthor && anon && (
                      <button className="qd-anon-toggle" onClick={() => setShowAnon(s => !s)}>
                        {showAnon ? <Eye size={13} /> : <Shield size={13} />}
                        {showAnon ? 'Original Görünüm' : 'Reviewer Görünüm'}
                      </button>
                    )}
                    <span className="qd-code-lang">{question.language}</span>
                  </div>
                </div>

                {viewingAnon && (
                  <div className="qd-anon-note">
                    <Shield size={13} /> 🔒 Bu kod gizlilik için anonimleştirilmiştir. Mantık ve imzaması korundu.
                    <span className="qd-diff-badge" title="Tahmini gizlenen hassas veri">
                      <Lock size={12} /> Hassas veriler gizlendi
                    </span>
                  </div>
                )}

                {codeToShow
                  ? <pre className="code-block">{codeToShow}</pre>
                  : <div className="qd-code-placeholder"><Lock size={18} /> Code is being anonymized for privacy.</div>}
              </div>
            );
          })()
        )}

        {/* Sandbox Execution Console */}
        {execResult && (
          <div className="qd-sandbox-console glass-card animate-fade-in">
            <div className="qd-console-header">
              <span className="qd-console-title"><Terminal size={15} /> Sandboxed Hata Doğrulama Konsolu (Zero-Leak Shield)</span>
              <div className="qd-console-badges">
                <span className={`badge ${execResult.exitCode === 0 ? 'badge-success' : 'badge-danger'}`}>
                  Exit: {execResult.exitCode}
                </span>
                <span className="badge badge-cyan">{execResult.durationMs} ms</span>
                <button className="btn btn-ghost btn-sm" onClick={() => setExecResult(null)}>Kapat</button>
              </div>
            </div>
            {execResult.error && (
              <div className="qd-console-error">
                <AlertTriangle size={15} /> {execResult.error}
              </div>
            )}
            <pre className="qd-console-output">
              {execResult.stdout || execResult.stderr || '[Çıktı üretilmedi - İşlem Başarılı]'}
            </pre>
          </div>
        )}

        {/* Answers */}
        <div className="qd-answers animate-fade-in stagger-2">
          <h2 className="qd-answers-title">{question.answers?.length || 0} Çözüm ve Hata Düzeltme Önerisi</h2>
          {question.answers?.map((a) => (
            <div key={a.id} className={`qd-answer glass-card ${a.isAccepted ? 'qd-accepted' : ''}`}>
              <div className="qd-answer-header">
                <div className="qd-answer-author">
                  {a.author && <img src={a.author.avatarUrl} className="qd-author-avatar" alt="" />}
                  <span className="qd-answer-username">{a.author?.username || 'anon'}</span>
                  {a.author && <span className={`rank-${a.author.rank.toLowerCase()}`} style={{fontSize:'0.75rem',fontWeight:700}}>{a.author.globalElo} Elo</span>}
                </div>
                <div className="qd-answer-actions">
                  <button className="btn btn-ghost btn-sm" onClick={() => runSandbox(a.code)} title="Bu çözüm önerisini test et">
                    <Play size={13} /> Deneyin
                  </button>
                  <button className="btn btn-ghost btn-sm" onClick={() => handleVote(a.id, 'up')}><ThumbsUp size={14} /> {a.upvotes}</button>
                  <button className="btn btn-ghost btn-sm" onClick={() => handleVote(a.id, 'down')}><ThumbsDown size={14} /> {a.downvotes}</button>
                  {user?.id === question.authorId && !a.isAccepted && (
                    <button className="btn btn-primary btn-sm" onClick={() => handleAccept(a.id)}><Check size={14} /> Çözüm Olarak Onayla</button>
                  )}
                  {a.isAccepted && <span className="badge badge-success"><Check size={12} /> Kabul Edildi</span>}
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
            <h3>Çözüm veya Hata Düzeltmeniz</h3>
            <textarea className="input" placeholder="Hata ayıkladığınız veya düzelttiğiniz kod blokları..." value={answerCode} onChange={e => setAnswerCode(e.target.value)} style={{ fontFamily: "'JetBrains Mono', monospace", minHeight: '130px' }} />
            <textarea className="input" placeholder="Ne hatası olduğunu ve nasıl düzelttiğinizi açıklayın (isteğe bağlı)..." value={answerExpl} onChange={e => setAnswerExpl(e.target.value)} style={{ minHeight: '80px' }} />
            <button className="btn btn-primary" disabled={submitting}><Send size={16} /> {submitting ? 'Gönderiliyor...' : 'Arenaya Çözümü Gönder'}</button>
          </form>
        )}
      </div>
    </div>
  );
}
