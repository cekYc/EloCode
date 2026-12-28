import { useEffect, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { Check, ThumbsDown, ThumbsUp } from 'lucide-react';
import { useAuth } from '../hooks/useAuth';
import { api, errorMessage } from '../lib/api';
import { timeAgo } from '../lib/format';
import type { Answer, Question } from '../lib/types';
import { Person, Rank } from './Badges';
import { Code, CopyButton } from './Code';
import { RunButton, RunOutput, useRunner } from './RunCode';
import { ErrorNotice } from './States';

interface AnswerCardProps {
  answer: Answer;
  question: Question;
  canRun: boolean;
  onAccepted: () => void;
}

export function AnswerCard({ answer, question, canRun, onAccepted }: AnswerCardProps) {
  const { user } = useAuth();
  const [votes, setVotes] = useState<{ upvotes: number; downvotes: number; vote: number }>({ ...answer, vote: 0 });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const runner = useRunner(question.language, canRun);

  // Other people vote too: follow the counts whenever the question is loaded again.
  useEffect(() => {
    setVotes((mine) => ({ ...mine, upvotes: answer.upvotes, downvotes: answer.downvotes }));
  }, [answer.upvotes, answer.downvotes]);

  const act = async (action: () => Promise<void>) => {
    setBusy(true);
    setError('');
    try {
      await action();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };
  const vote = (type: 'up' | 'down') => act(async () => setVotes(await api.voteAnswer(answer.id, type)));
  const accept = () => act(async () => {
    await api.acceptAnswer(answer.id);
    onAccepted();
  });

  const voteBlocked = !user ? 'Sign in to vote' : user.id === answer.authorId ? 'You cannot vote on your own answer' : '';
  const canAccept = user?.id === question.authorId && question.status === 'open';

  return (
    <article className={`panel answer ${answer.isAccepted ? 'accepted' : ''}`}>
      <div className="panel-header">
        <Person user={answer.author} />
        {answer.author && <Rank label={answer.author.rankLabel} />}
        <span className="muted small">{timeAgo(answer.createdAt)}</span>
        {answer.isAccepted && <span className="badge success"><Check size={14} aria-hidden /> Accepted</span>}
        <div className="row push" style={{ gap: 4 }}>
          <button className="vote" onClick={() => void vote('up')} disabled={busy || !!voteBlocked} title={voteBlocked || 'Helpful'}
            aria-label={`Helpful, ${votes.upvotes}`} aria-pressed={votes.vote === 1}><ThumbsUp size={16} /> {votes.upvotes}</button>
          <button className="vote" onClick={() => void vote('down')} disabled={busy || !!voteBlocked} title={voteBlocked || 'Not helpful'}
            aria-label={`Not helpful, ${votes.downvotes}`} aria-pressed={votes.vote === -1}><ThumbsDown size={16} /> {votes.downvotes}</button>
          {answer.code && <><CopyButton text={answer.code} /><RunButton runner={runner} code={answer.code} /></>}
          {canAccept && <button className="button primary compact" onClick={() => void accept()} disabled={busy}>Accept</button>}
        </div>
      </div>
      {answer.code && <Code code={answer.code} language={question.language} />}
      {answer.explanation && <p className="prose">{answer.explanation}</p>}
      <ErrorNotice message={error} />
      <RunOutput runner={runner} />
    </article>
  );
}

export function AnswerForm({ question, onAnswered }: { question: Question; onAnswered: (answer: Answer) => void }) {
  const { user } = useAuth();
  const { pathname } = useLocation();
  const [code, setCode] = useState('');
  const [explanation, setExplanation] = useState('');
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');

  if (question.status !== 'open') return null;
  if (!user) return <p className="muted"><Link to="/login" state={{ from: pathname }}>Sign in</Link> to answer this question.</p>;

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    setSending(true);
    setError('');
    try {
      onAnswered(await api.createAnswer(question.id, { code, explanation }));
      setCode('');
      setExplanation('');
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSending(false);
    }
  };

  return (
    <form className="panel padded stack" onSubmit={(e) => void submit(e)}>
      <h2>Your answer</h2>
      <label className="field">
        <span>Explanation</span>
        <textarea className="input" value={explanation} onChange={(e) => setExplanation(e.target.value)}
          placeholder="What was wrong, and why does your change fix it?" />
      </label>
      <label className="field">
        <span>Fixed code</span>
        <textarea className="input code-input" style={{ minHeight: 200 }} value={code} onChange={(e) => setCode(e.target.value)} spellCheck={false} />
      </label>
      <ErrorNotice message={error} />
      <div><button className="button primary" disabled={sending || !(code.trim() || explanation.trim())}>{sending ? 'Posting…' : 'Post answer'}</button></div>
    </form>
  );
}
