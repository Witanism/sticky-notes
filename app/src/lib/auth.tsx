// ログイン状態をアプリ全体で共有する。
import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react';

import { api, setToken, setUnauthorizedHandler, type User } from './api';
import { tokenStorage } from './token-storage';

type AuthState =
  | { status: 'loading' } // 起動直後、保存済みトークンを確認中
  | { status: 'signedOut' }
  | { status: 'signedIn'; user: User };

type AuthContextValue = {
  state: AuthState;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: 'loading' });

  const clear = useCallback(async () => {
    setToken(null);
    await tokenStorage.clear();
    setState({ status: 'signedOut' });
  }, []);

  // 起動時：保存済みトークンがあれば A04 で有効か確認する（設計書「画面遷移」1）。
  useEffect(() => {
    setUnauthorizedHandler(() => void clear());
    (async () => {
      const saved = await tokenStorage.get();
      if (!saved) return setState({ status: 'signedOut' });
      setToken(saved);
      try {
        const user = await api.me();
        setState({ status: 'signedIn', user });
      } catch {
        await clear();
      }
    })();
  }, [clear]);

  const start = useCallback(async (res: { token: string; user: User }) => {
    setToken(res.token);
    await tokenStorage.set(res.token);
    setState({ status: 'signedIn', user: res.user });
  }, []);

  const value: AuthContextValue = {
    state,
    signIn: async (email, password) => start(await api.login(email, password)),
    signUp: async (email, password) => start(await api.signup(email, password)),
    signOut: async () => {
      try {
        await api.logout();
      } finally {
        await clear();
      }
    },
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}
