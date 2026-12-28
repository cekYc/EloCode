import { Avatar, Rank } from '../components/Badges';
import { ErrorNotice, Loading } from '../components/States';
import { useQuery } from '../hooks/useQuery';
import { api } from '../lib/api';
import { duration, number } from '../lib/format';
import { languageName } from '../lib/languages';
import { rankLabel, tierClass } from '../lib/rank';

const METER_MAX = 3000;

export default function Profile({ id }: { id: string }) {
  const { data: user, error, loading, reload } = useQuery(() => api.getUser(id), [id]);
  if (!user) {
    return <div className="container">{loading ? <Loading /> : <ErrorNotice message={error} retry={() => void reload()} />}</div>;
  }

  const { stats } = user;
  const ratings = Object.entries(user.eloRatings).sort(([, a], [, b]) => b - a);
  const figures: [string, string][] = [
    ['Rating', number(user.globalElo)],
    ['Solved', number(stats.questionsSolved)],
    ['Asked', number(stats.questionsAsked)],
    ['Bounties earned', number(stats.bountyEarned)],
  ];
  // Not every account has these yet, and "0%" would read as a bad score.
  if (stats.acceptRate > 0) figures.push(['Accepted', `${stats.acceptRate}%`]);
  if (stats.avgResponseTime > 0) figures.push(['Usual response', duration(stats.avgResponseTime)]);

  return (
    <div className="container stack">
      <header className="profile-header">
        <Avatar name={user.username} size={72} />
        <div>
          <h1>{user.username}</h1>
          <Rank label={user.rankLabel} />
          {user.bio && <p className="muted">{user.bio}</p>}
        </div>
      </header>

      <section className="panel padded" aria-label="Summary">
        <dl className="figures">
          {figures.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}
        </dl>
      </section>

      <section className="panel padded">
        <h2>Languages</h2>
        {ratings.length === 0 && <p className="muted" style={{ marginTop: 8 }}>No ratings yet. The first accepted answer in a language starts one.</p>}
        <ul className="ratings">
          {ratings.map(([language, elo]) => {
            const label = rankLabel(elo);
            return (
              <li key={language}>
                <span>{languageName(language)}</span>
                <div className={`meter ${tierClass(label)}`} aria-hidden><div style={{ width: `${Math.min(100, (elo / METER_MAX) * 100)}%` }} /></div>
                <strong className="tabular">{number(elo)}</strong>
                <Rank label={label} />
              </li>
            );
          })}
        </ul>
      </section>
    </div>
  );
}
