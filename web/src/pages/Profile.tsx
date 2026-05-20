import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { api, type User } from '../lib/api';
import { Trophy, Flame, Target, Clock, Zap, TrendingUp } from 'lucide-react';
import './Profile.css';

export default function Profile() {
  const { id } = useParams<{ id: string }>();
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!id) return;
    api.getUser(id).then(setUser).catch(() => {}).finally(() => setLoading(false));
  }, [id]);

  if (loading) return <div className="container" style={{ padding: '80px 0', textAlign: 'center' }}>Loading...</div>;
  if (!user) return <div className="container" style={{ padding: '80px 0', textAlign: 'center' }}>User not found</div>;

  const topLang = Object.entries(user.eloRatings).sort(([,a], [,b]) => b - a);

  return (
    <div className="profile-page">
      <div className="container">
        {/* Profile Header */}
        <div className="profile-header glass-card animate-fade-in">
          <div className="profile-hero">
            <img src={user.avatarUrl} alt={user.username} className="profile-avatar" />
            <div className="profile-info">
              <h1 className="profile-username">{user.username}</h1>
              <p className="profile-bio">{user.bio}</p>
              <div className="profile-rank-badge">
                <span className={`rank-tier rank-${user.rank.toLowerCase()}`}>{user.rank}</span>
                <span className="rank-elo">{user.globalElo} Elo</span>
              </div>
            </div>
          </div>
        </div>

        {/* Stats Grid */}
        <div className="profile-stats animate-fade-in stagger-1">
          <StatCard icon={<Trophy size={22} />} value={user.stats.questionsSolved} label="Solved" color="var(--accent-primary)" />
          <StatCard icon={<Target size={22} />} value={`${user.stats.acceptRate}%`} label="Accept Rate" color="var(--accent-success)" />
          <StatCard icon={<Flame size={22} />} value={user.stats.streak} label="Day Streak" color="var(--accent-danger)" />
          <StatCard icon={<Clock size={22} />} value={`${Math.round(user.stats.avgResponseTime / 60)}m`} label="Avg Response" color="var(--accent-secondary)" />
          <StatCard icon={<Zap size={22} />} value={user.stats.bountyEarned.toLocaleString()} label="Bounty Earned" color="var(--accent-bounty)" />
          <StatCard icon={<TrendingUp size={22} />} value={user.stats.questionsAsked} label="Asked" color="var(--text-secondary)" />
        </div>

        {/* Language Elos */}
        <div className="profile-languages glass-card animate-fade-in stagger-2">
          <h2 className="section-subtitle">Language Ratings</h2>
          <div className="lang-bars">
            {topLang.map(([lang, elo]) => {
              const tier = getTier(elo);
              const pct = Math.min((elo / 3000) * 100, 100);
              return (
                <div key={lang} className="lang-bar-row">
                  <span className="lang-label">{lang.toUpperCase()}</span>
                  <div className="lang-bar-track">
                    <div className="lang-bar-fill" style={{ width: `${pct}%`, background: getTierColor(tier) }} />
                  </div>
                  <span className={`lang-elo rank-${tier.toLowerCase()}`}>{elo}</span>
                  <span className={`lang-tier rank-${tier.toLowerCase()}`}>{tier}</span>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
}

function StatCard({ icon, value, label, color }: { icon: React.ReactNode; value: string | number; label: string; color: string }) {
  return (
    <div className="stat-card glass-card">
      <div className="stat-icon" style={{ color }}>{icon}</div>
      <div className="stat-value">{value}</div>
      <div className="stat-label">{label}</div>
    </div>
  );
}

function getTier(elo: number): string {
  if (elo >= 2400) return 'Radiant';
  if (elo >= 2000) return 'Diamond';
  if (elo >= 1700) return 'Platinum';
  if (elo >= 1400) return 'Gold';
  if (elo >= 1100) return 'Silver';
  if (elo >= 800) return 'Bronze';
  return 'Iron';
}

function getTierColor(tier: string): string {
  const colors: Record<string, string> = {
    Iron: '#6b7280', Bronze: '#cd7f32', Silver: '#c0c0c0',
    Gold: '#ffd700', Platinum: '#00cec9', Diamond: '#7c3aed',
    Radiant: 'linear-gradient(90deg, #f59e0b, #ef4444, #ec4899, #7c3aed)',
  };
  return colors[tier] || '#6b7280';
}
