import { useSearchParams } from 'react-router-dom';
import { Person, Rank } from '../components/Badges';
import { Empty, ErrorNotice, Loading, PageHeader } from '../components/States';
import { useAuth } from '../hooks/useAuth';
import { useQuery } from '../hooks/useQuery';
import { api } from '../lib/api';
import { number } from '../lib/format';
import { LANGUAGES, languageName } from '../lib/languages';
import { RANKS, tierClass } from '../lib/rank';

export default function Leaderboard() {
  const { user } = useAuth();
  const [params, setParams] = useSearchParams();
  const language = params.get('language') ?? '';
  const { data: entries, error, loading, reload } = useQuery(() => api.getLeaderboard(language), [language]);

  return (
    <div className="container">
      <PageHeader title="Leaderboard" intro="The overall rating is the average of a person's language ratings.">
        <select className="input" aria-label="Ranking" value={language} onChange={(e) => setParams(e.target.value ? { language: e.target.value } : {})}>
          <option value="">Overall</option>
          {LANGUAGES.map((l) => <option key={l} value={l}>{languageName(l)}</option>)}
        </select>
      </PageHeader>

      <ErrorNotice message={error} retry={() => void reload()} />
      {!entries && loading && <Loading />}
      {entries && !error && (
        <div className={`panel table-scroll ${loading ? 'stale' : ''}`}>
          {entries.length === 0 ? <Empty title="Nobody is rated in this language yet" /> : (
            <table className="table">
              <thead>
                <tr><th>Place</th><th>Developer</th><th className="optional">Rank</th><th className="numeric optional">Solved</th><th className="numeric">Rating</th></tr>
              </thead>
              <tbody>
                {entries.map((entry) => (
                  <tr key={entry.user.id} className={entry.user.id === user?.id ? 'me' : ''}>
                    <td className="tabular">{entry.rank}</td>
                    <td><Person user={entry.user} size={30} /></td>
                    <td className="optional"><Rank label={entry.label} /></td>
                    <td className="numeric optional">{number(entry.user.stats.questionsSolved)}</td>
                    <td className="numeric"><strong>{number(entry.elo)}</strong></td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}

      <section className="section">
        <h2>Ranks</h2>
        <ul className="rank-scale">
          {RANKS.map(({ tier, from }) => (
            <li key={tier} className={`rank ${tierClass(tier)}`}>{tier}<span>{from ? `from ${from}` : 'below 1000'}</span></li>
          ))}
        </ul>
      </section>
    </div>
  );
}
