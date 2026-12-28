import { Link, useSearchParams } from 'react-router-dom';
import { MessageSquare } from 'lucide-react';
import { Bounty, DifficultyBadge, LanguageBadge, StatusBadge } from '../components/Badges';
import { Empty, ErrorNotice, Loading, PageHeader } from '../components/States';
import { useLiveEvent } from '../hooks/useLive';
import { useQuery } from '../hooks/useQuery';
import { api } from '../lib/api';
import { plural, timeAgo } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import type { Question } from '../lib/types';

const STATUSES = [
  { value: 'open', label: 'Open' },
  { value: 'solved', label: 'Solved' },
  { value: 'all', label: 'All' },
];

export default function Arena() {
  // Filters live in the URL, so they survive going back and can be shared.
  const [params, setParams] = useSearchParams();
  const language = params.get('language') ?? '';
  const status = params.get('status') ?? 'open';
  const page = Math.max(1, Number(params.get('page')) || 1);

  const { data, error, loading, reload } = useQuery(
    () => api.getQuestions({ language, status: status === 'all' ? '' : status, page }),
    [language, status, page],
  );
  useLiveEvent('new_question', () => { if (page === 1) void reload(); });

  const setFilter = (name: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(name, value);
    else next.delete(name);
    if (name !== 'page') next.delete('page');
    setParams(next);
  };

  return (
    <div className="container">
      <PageHeader title="Ask a person" intro="When an AI gets stuck, ask a developer who is rated in that language. They only see the masked code.">
        <Link to="/queue" className="button">Answer questions</Link>
        <Link to="/arena/new" className="button primary">Ask a question</Link>
      </PageHeader>

      <div className="filters">
        <div className="segmented" role="group" aria-label="Status">
          {STATUSES.map((s) => (
            <button key={s.value} aria-pressed={status === s.value} onClick={() => setFilter('status', s.value)}>{s.label}</button>
          ))}
        </div>
        <select className="input" aria-label="Language" value={language} onChange={(e) => setFilter('language', e.target.value)}>
          <option value="">All languages</option>
          {LANGUAGES.map((l) => <option key={l} value={l}>{languageName(l)}</option>)}
        </select>
        {data && <span className="muted push tabular">{plural(data.total, 'question')}</span>}
      </div>

      <ErrorNotice message={error} retry={() => void reload()} />
      {!data && loading && <Loading />}
      {data && !error && (
        <div className={`panel ${loading ? 'stale' : ''}`}>
          {data.data.length === 0
            ? <Empty title="No questions here"><p>Try another filter, or ask the first one yourself.</p></Empty>
            : data.data.map((q) => <QuestionRow key={q.id} question={q} />)}
        </div>
      )}

      {data && data.totalPages > 1 && (
        <nav className="pager" aria-label="Pages">
          <button className="button" disabled={page <= 1} onClick={() => setFilter('page', String(page - 1))}>Previous</button>
          <span className="tabular">Page {page} of {data.totalPages}</span>
          <button className="button" disabled={page >= data.totalPages} onClick={() => setFilter('page', String(page + 1))}>Next</button>
        </nav>
      )}
    </div>
  );
}

function QuestionRow({ question: q }: { question: Question }) {
  return (
    <article className="question-row">
      <div>
        <h2><Link to={`/arena/${q.id}`}>{q.title}</Link></h2>
        <div className="question-meta">
          {q.status !== 'open' && <StatusBadge status={q.status} />}
          <LanguageBadge language={q.language} />
          <DifficultyBadge level={q.difficulty} />
          <span>{q.author?.username ?? 'Deleted account'}, {timeAgo(q.createdAt)}</span>
        </div>
      </div>
      <div className="question-side">
        {q.bounty > 0 && <Bounty amount={q.bounty} />}
        <span className="muted row small tabular" style={{ gap: 5 }} title={plural(q.answerCount, 'answer')}>
          <MessageSquare size={15} aria-hidden /> {q.answerCount}<span className="visually-hidden"> answers</span>
        </span>
      </div>
    </article>
  );
}
