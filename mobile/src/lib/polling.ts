import { useEffect, useRef, useState } from 'react';
import { AppState } from 'react-native';

export function useAppActive(): boolean {
  const [active, setActive] = useState(AppState.currentState === 'active');
  useEffect(() => {
    const subscription = AppState.addEventListener('change', (state) => {
      setActive(state === 'active');
    });
    return () => subscription.remove();
  }, []);
  return active;
}

/** Refetches every intervalMs only while `enabled` is true and the app is in front. */
export function useParsingPoll(refetch: () => void, enabled: boolean, intervalMs = 2000): void {
  const appActive = useAppActive();
  const ref = useRef(refetch);
  ref.current = refetch;

  useEffect(() => {
    if (!enabled || !appActive) return;
    const timer = setInterval(() => ref.current(), intervalMs);
    return () => clearInterval(timer);
  }, [enabled, appActive, intervalMs]);
}
