import { Link } from 'react-router-dom';
import { Zap, Shield, Target, Users, Terminal, Trophy, ChevronRight, Sparkles, Lock, Eye, Code2 } from 'lucide-react';
import { useEffect, useState } from 'react';
import { api, type Stats } from '../lib/api';
import './Landing.css';

export default function Landing() {
  const [stats, setStats] = useState<Stats | null>(null);

  useEffect(() => {
    api.getStats().then(setStats).catch(() => {});
  }, []);

  return (
    <div className="landing">
      {/* Hero */}
      <section className="hero">
        <div className="hero-bg-orbs">
          <div className="orb orb-1" />
          <div className="orb orb-2" />
          <div className="orb orb-3" />
        </div>
        <div className="container hero-content">
          <div className="hero-badge animate-fade-in">
            <Sparkles size={14} /> Privacy-First Code Arena
          </div>
          <h1 className="hero-title animate-fade-in stagger-1">
            Rank Up Your
            <span className="gradient-text"> Engineering</span>
            <br />Skills in the Arena
          </h1>
          <p className="hero-subtitle animate-fade-in stagger-2">
            Share code without exposing secrets. Get expert help matched to your exact problem.
            <br />Earn Elo. Climb ranks. Build your verified engineering reputation.
          </p>
          <div className="hero-actions animate-fade-in stagger-3">
            <Link to="/arena" className="btn btn-primary btn-lg">
              <Swords size={20} /> Enter the Arena
            </Link>
            <Link to="/leaderboard" className="btn btn-secondary btn-lg">
              <Trophy size={20} /> View Rankings
            </Link>
          </div>

          {stats && (
            <div className="hero-stats animate-fade-in stagger-4">
              <div className="hero-stat">
                <span className="hero-stat-value">{stats.totalUsers.toLocaleString()}</span>
                <span className="hero-stat-label">Engineers</span>
              </div>
              <div className="hero-stat-divider" />
              <div className="hero-stat">
                <span className="hero-stat-value">{stats.totalQuestions.toLocaleString()}</span>
                <span className="hero-stat-label">Challenges</span>
              </div>
              <div className="hero-stat-divider" />
              <div className="hero-stat">
                <span className="hero-stat-value">{stats.totalSolved.toLocaleString()}</span>
                <span className="hero-stat-label">Solved</span>
              </div>
              <div className="hero-stat-divider" />
              <div className="hero-stat">
                <span className="hero-stat-value live-indicator">{stats.onlineNow}</span>
                <span className="hero-stat-label">Online Now</span>
              </div>
            </div>
          )}
        </div>
        <div className="hero-code-preview animate-fade-in stagger-4">
          <div className="code-window">
            <div className="code-window-header">
              <div className="code-dot red" /><div className="code-dot yellow" /><div className="code-dot green" />
              <span className="code-filename">terminal</span>
            </div>
            <pre className="code-body">
{`$ elocode push --lines 45-90 main.go

⚡ Anonymizing code...
🔒 Secrets masked: 3 (db_conn, api_key, jwt_secret)
🏷️  Tags detected: [go, concurrency, goroutine-leak]
📊 Difficulty: Hard (Elo 1800+)
🎯 Matching experts... 4 found

✅ Challenge #2847 pushed to arena!
   Bounty: 300 pts | Expires: 24h`}
            </pre>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="features-section">
        <div className="container">
          <h2 className="section-title">
            <span className="gradient-text">Three Pillars</span> of EloCode
          </h2>
          <div className="features-grid">
            <FeatureCard icon={<Shield size={28} />} title="The Anonymizer" desc="AST-powered code masking. Share your bug without exposing secrets, API keys, or business logic. Your code's structure stays intact — only sensitive data gets redacted." color="var(--accent-primary)" />
            <FeatureCard icon={<Target size={28} />} title="Elo Matchmaking" desc="Problems are routed to experts by difficulty and language Elo. Senior devs handle memory leaks; juniors tackle CSS bugs. No noise, only signal." color="var(--accent-secondary)" />
            <FeatureCard icon={<Lock size={28} />} title="Sandboxed Execution" desc="Solutions run in isolated WASM containers. No filesystem access, no network calls. Pure computation in ephemeral micro-sandboxes." color="var(--accent-success)" />
          </div>
        </div>
      </section>

      {/* How it Works */}
      <section className="how-section">
        <div className="container">
          <h2 className="section-title">How the <span className="gradient-text">Arena</span> Works</h2>
          <div className="steps-grid">
            <Step num={1} icon={<Code2 size={24} />} title="Push Your Code" desc="Select problematic code in your IDE or CLI. EloCode anonymizes it instantly." />
            <Step num={2} icon={<Eye size={24} />} title="Experts Matched" desc="Your question routes to developers with the right Elo in that language domain." />
            <Step num={3} icon={<Zap size={24} />} title="Solution Patched" desc="The accepted fix appears as an inline diff in your editor. One click to apply." />
            <Step num={4} icon={<Trophy size={24} />} title="Both Rank Up" desc="Solver gains Elo, asker gets their fix. Bounty tokens awarded. Everyone wins." />
          </div>
        </div>
      </section>

      {/* Ranks */}
      <section className="ranks-section">
        <div className="container">
          <h2 className="section-title">The <span className="gradient-text">Rank System</span></h2>
          <div className="ranks-grid">
            {[
              { name: 'Iron', range: '0–799', color: 'var(--rank-iron)' },
              { name: 'Bronze', range: '800–1099', color: 'var(--rank-bronze)' },
              { name: 'Silver', range: '1100–1399', color: 'var(--rank-silver)' },
              { name: 'Gold', range: '1400–1699', color: 'var(--rank-gold)' },
              { name: 'Platinum', range: '1700–1999', color: 'var(--rank-platinum)' },
              { name: 'Diamond', range: '2000–2399', color: 'var(--rank-diamond)' },
              { name: 'Radiant', range: '2400+', color: '' },
            ].map((r) => (
              <div key={r.name} className="rank-card glass-card">
                <div className="rank-emblem" style={r.name === 'Radiant' ? { background: 'var(--rank-radiant)' } : { background: r.color }} />
                <span className={`rank-name ${r.name === 'Radiant' ? 'rank-radiant' : ''}`} style={r.name !== 'Radiant' ? { color: r.color } : {}}>{r.name}</span>
                <span className="rank-range">{r.range}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="cta-section">
        <div className="container text-center">
          <h2 className="cta-title">Ready to <span className="gradient-text">Prove Your Skill</span>?</h2>
          <p className="cta-subtitle">Join the arena. Solve real problems. Build your verified engineering reputation.</p>
          <Link to="/register" className="btn btn-primary btn-lg">
            <Zap size={20} /> Create Free Account <ChevronRight size={18} />
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer className="footer">
        <div className="container flex items-center justify-between">
          <span className="footer-brand">EloCode © 2026</span>
          <div className="flex gap-md">
            <a href="#" className="footer-link">GitHub</a>
            <a href="#" className="footer-link">Docs</a>
            <a href="#" className="footer-link">Discord</a>
          </div>
        </div>
      </footer>
    </div>
  );
}

function Swords({ size }: { size: number }) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M14.5 17.5L3 6V3h3l11.5 11.5"/><path d="M13 19l6-6"/><path d="M16 16l4 4"/><path d="M19 21l2-2"/><path d="M14.5 6.5L18 3h3v3l-11.5 11.5"/><path d="M5 14l4 4"/><path d="M7 17l-3 3"/></svg>;
}

function FeatureCard({ icon, title, desc, color }: { icon: React.ReactNode; title: string; desc: string; color: string }) {
  return (
    <div className="feature-card glass-card">
      <div className="feature-icon" style={{ color, background: `${color}15` }}>{icon}</div>
      <h3 className="feature-title">{title}</h3>
      <p className="feature-desc">{desc}</p>
    </div>
  );
}

function Step({ num, icon, title, desc }: { num: number; icon: React.ReactNode; title: string; desc: string }) {
  return (
    <div className="step-card">
      <div className="step-num">{num}</div>
      <div className="step-icon">{icon}</div>
      <h3 className="step-title">{title}</h3>
      <p className="step-desc">{desc}</p>
    </div>
  );
}
