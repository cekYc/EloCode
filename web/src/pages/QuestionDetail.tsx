import { useState } from 'react';
import { ShieldCheck, Users } from 'lucide-react';
import { AnswerCard, AnswerForm } from '../components/Answers';
import { Bounty, DifficultyBadge, LanguageBadge, Person, Rank, StatusBadge } from '../components/Badges';
import { Code, CopyButton } from '../components/Code';
import LiveRoom from '../components/LiveRoom';
import { RunButton, RunOutput, useRunner } from '../components/RunCode';
import { ErrorNotice, Loading } from '../components/States';
import { useAuth } from '../hooks/useAuth';
import { useLiveEvent } from '../hooks/useLive';
import { useQuery } from '../hooks/useQuery';
import { api } from '../lib/api';
import { number, plural, timeAgo } from '../lib/format';
import type { Answer, Question } from '../lib/types';

export default function QuestionDetail({ id }: { id: string }) {
  const { user } = useAuth();
  // Loads again after signing in or out: only the author gets the original code.
  const { data: question, setData, error, loading, reload } = useQuery(() => api.getQuestion(id), [id, user?.id]);
  const { data: sandbox } = useQuery(api.getSandbox, []);
  const [inRoom, setInRoom] = useState(false);
  const canRun = sandbox?.enabled ?? false;

  const addAnswer = (answer: Answer) => setData((q) => {
    if (!q || q.answers?.some((a) => a.id === answer.id)) return q;
    return { ...q, answers: [...(q.answers ?? []), answer] };
  });
  useLiveEvent('new_answer', (answer) => { if (answer.questionId === id) addAnswer(answer); });
  useLiveEvent('answer_accepted', ({ questionId }) => { if (questionId === id) void reload(); });

  if (!question) {
    return <div className="container">{loading ? <Loading /> : <ErrorNotice message={error} retry={() => void reload()} />}</div>;
  }
  const answers = question.answers ?? [];

  return (
    <div className="container question-layout">
      <header className="question-heading">
        <div className="row">
          <StatusBadge status={question.status} />
          <LanguageBadge language={question.language} />
          <DifficultyBadge level={question.difficulty} />
          {question.tags.map((tag) => <span key={tag} className="muted small">#{tag}</span>)}
        </div>
        <h1>{question.title}</h1>
      </header>

      <div className="stack">
        {question.description && <p className="prose">{question.description}</p>}

        {inRoom
          ? <LiveRoom questionId={id} language={question.language} initialCode={question.anonymizedCode ?? ''} canRun={canRun} />
          : <QuestionCode question={question} isAuthor={user?.id === question.authorId} canRun={canRun} />}

        <h2>{answers.length ? plural(answers.length, 'answer') : 'No answers yet'}</h2>
        {answers.map((answer) => (
          <AnswerCard key={answer.id} answer={answer} question={question} canRun={canRun} onAccepted={() => void reload()} />
        ))}
        <AnswerForm question={question} onAnswered={addAnswer} />
      </div>

      <aside className="panel padded stack">
        <dl className="facts">
          <div><dt>Asked by</dt><dd><Person user={question.author} /></dd></div>
          <div><dt>Bounty</dt><dd>{question.bounty ? <Bounty amount={question.bounty} /> : 'None'}</dd></div>
          <div><dt>Suggested rating</dt><dd className="tabular">{question.minElo ? `${question.minElo} or higher` : 'Any'}</dd></div>
          {question.matchedExpert && (
            <div><dt>Matched expert</dt><dd><Person user={question.matchedExpert} /> <Rank label={question.matchedExpert.rankLabel} /></dd></div>
          )}
          <div><dt>Asked</dt><dd>{timeAgo(question.createdAt)}</dd></div>
          <div><dt>Views</dt><dd className="tabular">{number(question.viewCount)}</dd></div>
        </dl>
        <button className="button wide" onClick={() => setInRoom(!inRoom)}>
          <Users size={17} aria-hidden /> {inRoom ? 'Leave shared editor' : 'Edit together'}
        </button>
      </aside>
    </div>
  );
}

function QuestionCode({ question, isAuthor, canRun }: { question: Question; isAuthor: boolean; canRun: boolean }) {
  const [showOriginal, setShowOriginal] = useState(isAuthor);
  const runner = useRunner(question.language, canRun);
  const masked = question.anonymizedCode ?? '';
  const original = isAuthor && showOriginal;
  const code = original ? question.code : masked;

  return (
    <>
      <section className="panel" aria-label="Code">
        <div className="panel-header">
          {isAuthor ? (
            <div className="segmented" role="group" aria-label="Version">
              <button aria-pressed={original} onClick={() => setShowOriginal(true)}>Your code</button>
              <button aria-pressed={!original} onClick={() => setShowOriginal(false)}>What others see</button>
            </div>
          ) : (
            <span className="muted row small" style={{ gap: 6 }}><ShieldCheck size={16} aria-hidden /> Secrets and names are masked</span>
          )}
          <div className="row push" style={{ gap: 4 }}>
            <CopyButton text={code} />
            <RunButton runner={runner} code={code} />
          </div>
        </div>
        <Code code={code} language={question.language} compareWith={isAuthor && !original ? question.code : undefined} />
      </section>
      <RunOutput runner={runner} />
    </>
  );
}
