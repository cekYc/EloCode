import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { api, ApiError, token } from '../lib/api';
import type { User } from '../lib/types';

interface Auth {
  user: User | null;
  /** True until we know whether the visitor is signed in. */
  loading: boolean;
  signIn: (session: { token: string; user: User }) => void;
  signOut: () => void;
  /** Fetch the user again after their balance or rating changed. */
  refresh: () => Promise<void>;
}

const AuthContext = createContext<Auth | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(token.get() !== null);

  const signOut = useCallback(() => {
    token.clear();
    setUser(null);
  }, []);

  const refresh = useCallback(async () => {
    try {
      setUser(await api.getMe());
    } catch (error) {
      // Stay signed in while the server is unreachable; only a refusal counts.
      if (error instanceof ApiError && error.status === 401) signOut();
    }
  }, [signOut]);

  useEffect(() => {
    if (token.get()) void refresh().finally(() => setLoading(false));
  }, [refresh]);

  const signIn = useCallback((session: { token: string; user: User }) => {
    token.set(session.token);
    setUser(session.user);
  }, []);

  const value = useMemo(() => ({ user, loading, signIn, signOut, refresh }), [user, loading, signIn, signOut, refresh]);
  return <AuthContext value={value}>{children}</AuthContext>;
}

export function useAuth(): Auth {
  const auth = useContext(AuthContext);
  if (!auth) throw new Error('useAuth needs an AuthProvider');
  return auth;
}
