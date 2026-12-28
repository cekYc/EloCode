import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Avatar, Bounty, DifficultyBadge, LanguageBadge } from '../components/Badges';
import { Empty, ErrorNotice, Loading, PageHeader } from '../components/States';
import { useAuth } from '../hooks/useAuth';
import { useLiveEvent } from '../hooks/useLive';
import { useQuery } from '../hooks/useQuery';
import { api, errorMessage } from '../lib/api';
import { duration, number } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import type { Expert, QueueStatus } from '../lib/types';

export default function Queue() {
  const { user } = useAuth();
  const { data: status, error, loading, reload } = useQuery(api.getQueueStatus, []);
  const refresh = () => void reload();
  useLiveEvent('queue_update', refresh);
  useLiveEvent('expert_matched', refresh);
  useLiveEvent('new_question', refresh);
  useLiveEvent('answer_accepted', refresh);

  return (
    <div className="container stack">
      <PageHeader title="Answer questions" intro="Open questions are offered to the online expert whose rating in that language fits best." />
      <ErrorNotice message={error} retry={refresh} />
      {!status && loading && <Loading />}
      {status && (
        <>
          <Availability me={status.experts.find((e) => e.userId === user?.id)} onChange={refresh} />
          <section className="panel padded" aria-label="Summary">
            <dl className="figures">
              <div><dt>Waiting</dt><dd>{number(status.pending)}</dd></div>
              <div><dt>Average wait</dt><dd>{status.pending ? duration(status.avgWaitSeconds) : 'None'}</dd></div>
              <div><dt>Experts online</dt><dd>{number(status.experts.length)}</dd></div>
              <div><dt>Matches today</dt><dd>{number(status.matchesToday)}</dd></div>
            </dl>
          </section>
          <WaitingQuestions items={status.items} />
          <section className="stack" style={{ gap: 12 }}>
            <h2>Experts online</h2>
            {status.experts.length === 0
              ? <p className="muted">Nobody is online right now. Questions wait until someone is.</p>
              : <div className="experts">{status.experts.map((e) => <ExpertCard key={e.userId} expert={e} />)}</div>}
          </section>
        </>
      )}
    </div>
  );
}

function Availability({ me, onChange }: { me?: Expert; onChange: () => void }) {
  const { user } = useAuth();
  const [chosen, setChosen] = useState<string[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  if (!user) {
    return <p className="notice"><span><Link to="/login" state={{ from: '/queue' }}>Sign in</Link> to receive questions as an expert.</span></p>;
  }
  const languages = chosen ?? Object.keys(user.eloRatings).filter((l) => LANGUAGES.includes(l));
  const toggle = (language: string) =>
    setChosen(languages.includes(language) ? languages.filter((l) => l !== language) : [...languages, language]);

  const change = async (action: () => Promise<unknown>) => {
    setBusy(true);
    setError('');
    try {
      await action();
      onChange();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="panel padded stack" style={{ gap: 16 }}>
      {me ? (
        <div className="row">
          <div>
            <h2>You are online</h2>
            <p className="muted">
              {me.available ? 'We will notify you when a question fits.' : 'You have an open question. You get the next one once it is solved.'}
              {' '}Languages: {me.languages.map(languageName).join(', ')}
            </p>
          </div>
          <button className="button push" disabled={busy} onClick={() => void change(api.leaveExpertPool)}>Go offline</button>
        </div>
      ) : (
        <>
          <div>
            <h2>Receive questions</h2>
            <p className="muted">Choose the languages you can review, then go online.</p>
          </div>
          <div className="chips" role="group" aria-label="Languages">
            {LANGUAGES.map((l) => (
              <label key={l} className="chip">
                <input type="checkbox" className="visually-hidden" checked={languages.includes(l)} onChange={() => toggle(l)} /> {languageName(l)}
              </label>
            ))}
          </div>
          <div>
            <button className="button primary" disabled={busy || languages.length === 0} onClick={() => void change(() => api.joinExpertPool(languages))}>Go online</button>
          </div>
        </>
      )}
      <ErrorNotice message={error} />
    </section>
  );
}

function WaitingQuestions({ items }: { items: QueueStatus['items'] }) {
  return (
    <section className="stack" style={{ gap: 12 }}>
      <h2>Questions in the queue</h2>
      <div className="panel table-scroll">
        {items.length === 0 ? <Empty title="The queue is empty"><p>Every open question has been solved.</p></Empty> : (
          <table className="table">
            <thead>
              <tr><th>Question</th><th>Language</th><th className="optional">Difficulty</th><th className="numeric optional">Bounty</th><th className="optional">Waiting</th><th>Status</th></tr>
            </thead>
            <tbody>
              {items.map((item) => (
                <tr key={item.questionId}>
                  <td><Link to={`/arena/${item.questionId}`}>{item.title}</Link></td>
                  <td><LanguageBadge language={item.language} /></td>
                  <td className="optional"><DifficultyBadge level={item.difficulty} /></td>
                  <td className="numeric optional">{item.bounty > 0 ? <Bounty amount={item.bounty} /> : <span className="muted">None</span>}</td>
                  <td className="optional tabular">{duration((Date.now() - new Date(item.enqueuedAt).getTime()) / 1000)}</td>
                  <td>{item.status === 'matched' ? <span className="badge success">Matched</span> : <span className="badge">Waiting</span>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </section>
  );
}

function ExpertCard({ expert }: { expert: Expert }) {
  return (
    <Link to={`/profile/${expert.userId}`} className="panel expert-card" style={{ color: 'inherit' }}>
      <Avatar name={expert.username} size={36} />
      <div>
        <strong>{expert.username}</strong> <span className="muted tabular">{number(expert.globalElo)}</span>
        <p className="muted small">{expert.languages.map(languageName).join(', ')}</p>
      </div>
      <span className={`badge push ${expert.available ? 'success' : ''}`}>{expert.available ? 'Free' : 'Busy'}</span>
    </Link>
  );
}
