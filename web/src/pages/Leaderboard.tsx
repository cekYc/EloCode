import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, type LeaderboardEntry } from '../lib/api';
import { Trophy, Medal, Crown, Star } from 'lucide-react';
import './Leaderboard.css';

const LANGS = ['global', 'rust', 'go', 'c++', 'c', 'python', 'typescript', 'java'];

export default function Leaderboard() {
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [lang, setLang] = useState('global');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    api.getLeaderboard(lang).then(setEntries).catch(() => {}).finally(() => setLoading(false));
  }, [lang]);

  const rankIcon = (rank: number) => {
    if (rank === 1) return <Crown size={20} className="rank-1-icon" />;
    if (rank === 2) return <Medal size={20} className="rank-2-icon" />;
    if (rank === 3) return <Medal size={20} className="rank-3-icon" />;
    return <span className="rank-number">#{rank}</span>;
  };

  return (
    <div className="leaderboard-page">
      <div className="container">
        <div className="lb-header">
          <h1 className="lb-title"><Trophy size={28} /> Leaderboard</h1>
          <p className="lb-subtitle">Top engineers ranked by Elo across all domains</p>
        </div>

        <div className="lb-filters">
          {LANGS.map(l => (
            <button key={l} className={`filter-chip ${lang === l ? 'active' : ''}`} onClick={() => setLang(l)}>
              {l === 'global' ? '🌐 Global' : l.toUpperCase()}
            </button>
          ))}
        </div>

        <div className="lb-table glass-card">
          <div className="lb-table-header">
            <span className="lb-col-rank">Rank</span>
            <span className="lb-col-user">Engineer</span>
            <span className="lb-col-tier hide-mobile">Tier</span>
            <span className="lb-col-solved hide-mobile">Solved</span>
            <span className="lb-col-streak hide-mobile">Streak</span>
            <span className="lb-col-elo">Elo</span>
          </div>
          {loading ? (
            <div className="lb-loading">{[1,2,3,4,5].map(i => <div key={i} className="skeleton-row" />)}</div>
          ) : (
            entries.map((entry, i) => (
              <Link to={`/profile/${entry.user.id}`} key={entry.user.id}
                className={`lb-row animate-fade-in ${i < 3 ? `lb-top-${i+1}` : ''}`}
                style={{ animationDelay: `${i * 0.04}s` }}>
                <span className="lb-col-rank">{rankIcon(entry.rank)}</span>
                <span className="lb-col-user">
                  <img src={entry.user.avatarUrl} className="lb-avatar" alt="" />
                  <div className="lb-user-info">
                    <span className="lb-username">{entry.user.username}</span>
                    <span className="lb-bio">{entry.user.bio?.substring(0, 50)}</span>
                  </div>
                </span>
                <span className={`lb-col-tier hide-mobile rank-${entry.tier.toLowerCase()}`}>
                  {entry.label}
                </span>
                <span className="lb-col-solved hide-mobile">{entry.user.stats.questionsSolved}</span>
                <span className="lb-col-streak hide-mobile">🔥 {entry.user.stats.streak}</span>
                <span className="lb-col-elo">
                  <span className="elo-value">{entry.elo}</span>
                </span>
              </Link>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
