import { useEffect, useState, useCallback } from 'react';
import { api, WS_URL, type QueueStatus, type QueueItem, type QueueExpert } from '../lib/api';
import { useAuth } from '../hooks/useAuth';
import {
  Radio, Users, Clock, Trophy, Zap, Activity, Briefcase, CircleDot, Power, Loader2,
} from 'lucide-react';
import './MatchQueue.css';

// Fallback languages an expert covers when their profile has no Elo ratings yet.
const DEFAULT_LANGS = ['go', 'rust', 'python', 'javascript', 'typescript', 'cpp'];

/* ── Animated counter hook ───────────────────────── */
function useAnimatedCounter(target: number, durationMs = 600) {
  const [value, setValue] = useState(0);
  useEffect(() => {
    if (target === 0) { setValue(0); return; }
    const start = performance.now();
    const from = value;
    let raf: number;
    const step = (now: number) => {
      const t = Math.min((now - start) / durationMs, 1);
      // ease-out quad
      const eased = 1 - (1 - t) * (1 - t);
      setValue(Math.round(from + (target - from) * eased));
      if (t < 1) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
    return () => cancelAnimationFrame(raf);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [target, durationMs]);
  return value;
}

/* ── Helpers ──────────────────────────────────────── */
function formatWait(enqueuedAt: string): string {
  const diff = Math.max(0, Math.floor((Date.now() - new Date(enqueuedAt).getTime()) / 1000));
  if (diff < 60) return `${diff}s`;
  if (diff < 3600) return `${Math.floor(diff / 60)}m ${diff % 60}s`;
  return `${Math.floor(diff / 3600)}h ${Math.floor((diff % 3600) / 60)}m`;
}

function formatAvgWait(seconds: number): string {
  if (seconds < 60) return `${seconds}s`;
  return `${Math.floor(seconds / 60)}m ${seconds % 60}s`;
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

/* ── Component ───────────────────────────────────── */
export default function MatchQueue() {
  const { user } = useAuth();
  const [status, setStatus] = useState<QueueStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [live, setLive] = useState(false);
  const [joining, setJoining] = useState(false);

  // Is the current user currently registered in the expert pool?
  const isExpert = !!user && !!status?.experts?.some((e) => e.userId === user.id);

  const fetchData = useCallback(async () => {
    try {
      const data = await api.getQueueStatus();
      setStatus(data);
      setError('');
    } catch (err: any) {
      setError(err.message || 'Failed to load queue status');
    } finally {
      setLoading(false);
    }
  }, []);

  // Initial fetch on mount.
  useEffect(() => {
    fetchData();
  }, [fetchData]);

  // Real-time updates: refresh the instant the backend broadcasts a match or a
  // new question, instead of waiting for the next 5s poll.
  useEffect(() => {
    const clientId = user?.id ?? `spectator-${Math.random().toString(36).slice(2, 10)}`;
    let closed = false;
    let ws: WebSocket;
    try {
      ws = new WebSocket(`${WS_URL}?userId=${encodeURIComponent(clientId)}`);
    } catch {
      return;
    }
    ws.onopen = () => setLive(true);
    ws.onclose = () => { if (!closed) setLive(false); };
    ws.onerror = () => setLive(false);
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (['expert_matched', 'expert_routed', 'queue_update', 'new_question'].includes(msg.type)) {
          fetchData();
          if (msg.type === 'expert_matched' || msg.type === 'expert_routed') {
            setMatchPulse(true);
            setTimeout(() => setMatchPulse(false), 2000);
            const alertHtml = document.createElement('div');
            alertHtml.className = 'queue-toast-notification';
            alertHtml.innerHTML = '🎯 Uzman bulundu!';
            document.body.appendChild(alertHtml);
            setTimeout(() => {
              alertHtml.classList.add('hide');
              setTimeout(() => alertHtml.remove(), 400);
            }, 3000);
          }
        }
      } catch { /* ignore non-JSON frames */ }
    };
    return () => { closed = true; ws.close(); };
  }, [user?.id, fetchData]);

  const [matchPulse, setMatchPulse] = useState(false);

  // Toggle the current user's presence in the expert pool.
  const toggleExpert = useCallback(async () => {
    if (!user || joining) return;
    setJoining(true);
    try {
      if (isExpert) {
        await api.leaveExpertPool();
      } else {
        const langs = Object.keys(user.eloRatings ?? {});
        await api.joinExpertPool(langs.length ? langs : DEFAULT_LANGS);
      }
      await fetchData();
    } catch (err: any) {
      setError(err.message || 'Failed to update expert status');
    } finally {
      setJoining(false);
    }
  }, [user, isExpert, joining, fetchData]);

  // Animated counters
  const totalInQueue = useAnimatedCounter(status?.pending ?? 0);
  const avgWait = useAnimatedCounter(status?.avgWaitSeconds ?? 0);
  const onlineExperts = useAnimatedCounter(status?.experts?.length ?? 0);
  const matchesToday = useAnimatedCounter(status?.matchesToday ?? 0);

  return (
    <div className="queue-page">
      <div className="container">
        {/* Header */}
        <div className="queue-header">
          <div className="queue-header-top">
            <div>
              <h1 className="queue-title">
                <Radio size={26} /> Matchmaking Queue
                <span
                  className={`queue-live-dot ${live ? 'is-live' : 'is-offline'}`}
                  title={live ? 'Live · connected' : 'Reconnecting…'}
                />
              </h1>
              <p className="queue-subtitle">
                Real-time matchmaking dashboard — questions are routed to experts by Elo and language.
              </p>
            </div>

            {user && (
              <button
                className={`queue-expert-toggle ${isExpert ? 'online' : ''}`}
                onClick={toggleExpert}
                disabled={joining}
              >
                {joining ? <Loader2 size={16} className="spin" /> : <Power size={16} />}
                {isExpert ? 'Go Offline' : 'Go Online as Expert'}
              </button>
            )}
          </div>
        </div>

        {/* ── Stat Cards ───────────────────────────── */}
        <div className="queue-stats">
          <StatCard
            icon={<Users size={22} />}
            color="var(--accent-primary)"
            value={totalInQueue}
            label="In Queue"
          />
          <StatCard
            icon={<Clock size={22} />}
            color="var(--accent-secondary)"
            value={formatAvgWait(avgWait)}
            label="Avg Wait Time"
          />
          <StatCard
            icon={<Activity size={22} />}
            color="var(--accent-success)"
            value={onlineExperts}
            label="Online Experts"
          />
          <div className={matchPulse ? "queue-stat-pulse" : ""}>
            <StatCard
              icon={<Trophy size={22} />}
              color="var(--accent-bounty)"
              value={matchesToday}
              label="Matches Today"
            />
          </div>
        </div>

        {error && (
          <div className="queue-empty glass-card">
            <Activity size={36} />
            <p>{error}</p>
          </div>
        )}

        {/* ── Live Queue ───────────────────────────── */}
        <div className="queue-section-title">
          <CircleDot size={20} /> Live Queue
        </div>

        {loading ? (
          <div className="queue-loading">
            {[...Array(4)].map((_, i) => <div className="queue-skeleton" key={i} />)}
          </div>
        ) : status && status.items.length > 0 ? (
          <div className="queue-table-wrap glass-card" style={{ padding: 0, overflow: 'hidden' }}>
            <table className="queue-table">
              <thead>
                <tr style={{ opacity: 1, animation: 'none' }}>
                  <th>Language</th>
                  <th>Difficulty</th>
                  <th>Bounty</th>
                  <th>Waiting</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {status.items.map((item) => (
                  <QueueRow key={item.questionId} item={item} />
                ))}
              </tbody>
            </table>
          </div>
        ) : !error && (
          <div className="queue-empty glass-card">
            <Zap size={36} />
            <p>No questions in the queue right now.</p>
            <span style={{ fontSize: '0.85rem', color: 'var(--text-tertiary)' }}>
              Questions appear here as they enter matchmaking.
            </span>
          </div>
        )}

        {/* ── Expert Pool ──────────────────────────── */}
        <div className="queue-section-title" style={{ marginTop: 48 }}>
          <Users size={20} /> Expert Pool
        </div>

        {loading ? (
          <div className="queue-loading" style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill,minmax(260px,1fr))', gap: 16 }}>
            {[...Array(6)].map((_, i) => <div className="queue-skeleton" key={i} style={{ height: 80 }} />)}
          </div>
        ) : status && status.experts.length > 0 ? (
          <div className="queue-experts-grid">
            {status.experts.map((expert) => (
              <ExpertCard key={expert.userId} expert={expert} />
            ))}
          </div>
        ) : !error && (
          <div className="queue-empty glass-card">
            <Users size={36} />
            <p>No experts online at the moment.</p>
          </div>
        )}
      </div>
    </div>
  );
}

/* ── Sub-components ──────────────────────────────── */

function StatCard({ icon, color, value, label }: {
  icon: React.ReactNode; color: string; value: string | number; label: string;
}) {
  return (
    <div className="queue-stat-card glass-card">
      <div className="queue-stat-icon" style={{ color, background: `${color}15` }}>
        {icon}
      </div>
      <div className="queue-stat-content">
        <span className="queue-stat-value counter-animate">{value}</span>
        <span className="queue-stat-label">{label}</span>
      </div>
    </div>
  );
}

function QueueRow({ item }: { item: QueueItem }) {
  return (
    <tr>
      <td>
        <span className="queue-lang-badge">{item.language}</span>
      </td>
      <td>
        <span className={`queue-difficulty ${item.difficulty.toLowerCase()}`}>
          {capitalize(item.difficulty)}
        </span>
      </td>
      <td>
        <span className="queue-bounty">
          <Zap size={12} /> {item.bounty}
        </span>
      </td>
      <td>
        <span className="queue-wait">{formatWait(item.enqueuedAt)}</span>
      </td>
      <td>
        <span className={`queue-status ${item.status}`}>
          <span className="queue-status-dot" />
          {capitalize(item.status)}
        </span>
      </td>
    </tr>
  );
}

function ExpertCard({ expert }: { expert: QueueExpert }) {
  return (
    <div className="expert-card glass-card">
      <div className="expert-avatar-wrap">
        <img
          className="expert-avatar"
          src={`https://api.dicebear.com/7.x/identicon/svg?seed=${expert.username}`}
          alt={expert.username}
        />
        <span className={`expert-status-dot ${expert.available ? 'available' : 'busy'}`} />
      </div>
      <div className="expert-info">
        <div className="expert-name">{expert.username}</div>
        <div className="expert-elo">{expert.globalElo} Elo</div>
        <div className="expert-langs">
          {expert.languages.map((l) => (
            <span key={l} className="expert-lang-tag">{l}</span>
          ))}
        </div>
      </div>
      <div className="expert-jobs" title="Active jobs">
        <Briefcase size={14} />
        <span className="expert-jobs-count">{expert.activeJobs}</span>
      </div>
    </div>
  );
}
