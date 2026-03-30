// [traces-to: ALL features with search/filter inputs]
import { useState, useEffect } from 'react';

/**
 * Debounce a value — prevents triggering expensive operations on every keystroke.
 * Default 300ms per CLAUDE.md Performance Standards.
 */
export function useDebounce<T>(value: T, delay = 300): T {
  const [debouncedValue, setDebouncedValue] = useState<T>(value);

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return () => clearTimeout(timer);
  }, [value, delay]);

  return debouncedValue;
}
