import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { clearSession, loadSession, saveSession, touchSession, type Session } from './session';
import { setUnauthorizedHandler } from '../api/client';

type AuthContextValue = {
  session: Session | null;
  ready: boolean;
  error: string | null;
  signIn: (session: Session) => Promise<void>;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    loadSession()
      .then((stored) => {
        if (!active || !stored) return;
        const touched = touchSession(stored);
        setSession(touched);
        void saveSession(touched).catch(() => undefined);
      })
      .catch((cause: Error) => {
        if (active) setError(cause.message);
      })
      .finally(() => {
        if (active) setReady(true);
      });
    return () => {
      active = false;
    };
  }, []);

  const signIn = useCallback(async (next: Session) => {
    await saveSession(next);
    setSession(next);
    setError(null);
  }, []);

  const signOut = useCallback(async () => {
    try {
      await clearSession();
    } finally {
      setSession(null);
    }
  }, []);

  useEffect(() => {
    setUnauthorizedHandler(() => {
      void clearSession().finally(() => setSession(null));
    });
    return () => setUnauthorizedHandler(undefined);
  }, []);

  const value = useMemo(
    () => ({ session, ready, error, signIn, signOut }),
    [session, ready, error, signIn, signOut],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error('useAuth must be used inside AuthProvider');
  }
  return value;
}
