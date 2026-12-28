import { useCallback, useEffect, useRef, useState, type DependencyList } from 'react';
import { errorMessage } from '../lib/api';

/**
 * Loads data when the component appears and whenever deps change. Earlier data
 * stays available while new data loads; answers that arrive late are ignored.
 */
export function useQuery<T>(load: () => Promise<T>, deps: DependencyList) {
  const [data, setData] = useState<T>();
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const latest = useRef(0);

  const reload = useCallback(async () => {
    const current = ++latest.current;
    setLoading(true);
    try {
      const result = await load();
      if (current !== latest.current) return;
      setData(result);
      setError('');
    } catch (e) {
      if (current === latest.current) setError(errorMessage(e));
    } finally {
      if (current === latest.current) setLoading(false);
    }
  }, deps);

  useEffect(() => {
    void reload();
    return () => { latest.current++; };
  }, [reload]);

  return { data, setData, error, loading, reload };
}
