import { useMemo } from 'react';
import { ApiClient } from '../api/client';
import { useAuth } from './auth';

export function useApi(): ApiClient | null {
  const { session } = useAuth();
  return useMemo(
    () => (session ? new ApiClient(session.server, session.token) : null),
    [session],
  );
}
