import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { liveUrl, token } from '../lib/api';
import type { LiveEvents } from '../lib/types';
import { useAuth } from './useAuth';

type Listener = (payload: never) => void;

interface Live {
  connected: boolean;
  send: (message: { type: string; roomId?: string; payload?: unknown }) => void;
  subscribe: (type: string, listener: Listener) => () => void;
}

const LiveContext = createContext<Live | null>(null);

const MAX_RETRY_DELAY = 30_000;

/** Keeps one WebSocket open for the whole app and reconnects when it drops. */
export function LiveProvider({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth();
  const [connected, setConnected] = useState(false);
  const socket = useRef<WebSocket | null>(null);
  const listeners = useRef(new Map<string, Set<Listener>>());

  useEffect(() => {
    if (loading) return; // connect once, with the right identity
    let retry: number | undefined;
    let attempts = 0;
    let stopped = false;

    const connect = () => {
      const ws = new WebSocket(liveUrl(token.get()));
      socket.current = ws;
      ws.onopen = () => {
        attempts = 0;
        setConnected(true);
      };
      ws.onmessage = (message) => {
        const event = JSON.parse(message.data) as { type: string; payload: never };
        listeners.current.get(event.type)?.forEach((listener) => listener(event.payload));
      };
      ws.onclose = () => {
        if (stopped) return;
        setConnected(false);
        retry = window.setTimeout(connect, Math.min(1000 * 2 ** attempts++, MAX_RETRY_DELAY));
      };
    };
    connect();

    return () => {
      stopped = true;
      window.clearTimeout(retry);
      setConnected(false);
      socket.current?.close();
    };
  }, [loading, user?.id]);

  const send = useCallback<Live['send']>((message) => {
    if (socket.current?.readyState === WebSocket.OPEN) socket.current.send(JSON.stringify(message));
  }, []);

  const subscribe = useCallback<Live['subscribe']>((type, listener) => {
    const all = listeners.current;
    if (!all.has(type)) all.set(type, new Set());
    all.get(type)!.add(listener);
    return () => { all.get(type)!.delete(listener); };
  }, []);

  const value = useMemo(() => ({ connected, send, subscribe }), [connected, send, subscribe]);
  return <LiveContext value={value}>{children}</LiveContext>;
}

export function useLive(): Live {
  const live = useContext(LiveContext);
  if (!live) throw new Error('useLive needs a LiveProvider');
  return live;
}

/** Calls the handler for every event of one type while the component is shown. */
export function useLiveEvent<T extends keyof LiveEvents>(type: T, handler: (payload: LiveEvents[T]) => void) {
  const { subscribe } = useLive();
  const current = useRef(handler);
  useEffect(() => { current.current = handler; });
  useEffect(() => subscribe(type, ((payload: LiveEvents[T]) => current.current(payload)) as Listener), [subscribe, type]);
}
