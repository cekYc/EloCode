import { createContext, useContext, useEffect, useState, useCallback, type ReactNode } from 'react';
import { WS_URL } from '../lib/api';
import { useAuth } from './useAuth';

export interface Toast {
  id: string;
  kind: 'elo' | 'match' | 'info';
  title: string;
  body?: string;
}

interface NotificationCtx {
  toasts: Toast[];
  dismiss: (id: string) => void;
  connected: boolean;
}

const Ctx = createContext<NotificationCtx>({ toasts: [], dismiss: () => {}, connected: false });

const TOAST_TTL_MS = 6000;

export function NotificationProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth();
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [connected, setConnected] = useState(false);

  const push = useCallback((t: Omit<Toast, 'id'>) => {
    const id = Math.random().toString(36).slice(2);
    setToasts(prev => [...prev, { ...t, id }]);
    window.setTimeout(() => setToasts(prev => prev.filter(x => x.id !== id)), TOAST_TTL_MS);
  }, []);

  const dismiss = useCallback((id: string) => {
    setToasts(prev => prev.filter(x => x.id !== id));
  }, []);

  useEffect(() => {
    // Connect with the user id when logged in, so targeted events (elo_update,
    // notification) reach this client. Spectate (broadcast-only) otherwise.
    const clientId = user?.id ?? `spectator-${Math.random().toString(36).slice(2, 10)}`;
    let closedByUs = false;
    let retry: number | undefined;
    let ws: WebSocket | null = null;

    const connect = () => {
      try {
        ws = new WebSocket(`${WS_URL}?userId=${encodeURIComponent(clientId)}`);
      } catch {
        return;
      }
      ws.onopen = () => setConnected(true);
      ws.onclose = () => {
        setConnected(false);
        if (!closedByUs) retry = window.setTimeout(connect, 3000); // reconnect
      };
      ws.onmessage = (ev) => {
        let msg: any;
        try { msg = JSON.parse(ev.data); } catch { return; }
        handleEvent(msg, push, user?.id);
      };
    };
    connect();

    return () => {
      closedByUs = true;
      if (retry) window.clearTimeout(retry);
      ws?.close();
    };
  }, [user?.id, push]);

  return <Ctx.Provider value={{ toasts, dismiss, connected }}>{children}</Ctx.Provider>;
}

// handleEvent turns relevant WebSocket events into toasts. We only surface
// events that are personal to the viewer to avoid feed spam.
function handleEvent(msg: any, push: (t: Omit<Toast, 'id'>) => void, userId?: string) {
  switch (msg?.type) {
    case 'elo_update': {
      const r = msg.payload || {};
      if (userId && r.solverId && r.solverId !== userId) return; // not mine
      const lang = String(r.language || '').toUpperCase();
      const sign = r.eloDelta >= 0 ? '+' : '';
      const bounty = r.bountyAwarded ? ` · +${r.bountyAwarded} bounty` : '';
      push({
        kind: 'elo',
        title: 'Answer accepted 🎉',
        body: `${sign}${r.eloDelta} Elo (${lang} ${r.oldElo}→${r.newElo})${bounty}`,
      });
      break;
    }
    case 'notification': {
      const p = msg.payload || {};
      if (p.kind === 'matched') {
        const meta = [p.language, p.difficulty, p.bounty ? `${p.bounty} bounty` : '']
          .filter(Boolean).join(' · ');
        push({
          kind: 'match',
          title: 'New match 🎯',
          body: p.message ? `${p.message}${meta ? ` (${meta})` : ''}` : `Matched to a question (${meta})`,
        });
      }
      break;
    }
    default:
      break;
  }
}

export const useNotifications = () => useContext(Ctx);
