// [traces-to: frontend-scaffold]
import { useState, useEffect } from 'react';

/**
 * Debounces a value by delaying updates by `delay` milliseconds.
 * Required for search/filter inputs per Performance Standards rule.
 * Default delay: 300ms as per CLAUDE.md performance standards.
 */
export function useDebounce<T>(value: T, delay = 300): T {
  const [debouncedValue, setDebouncedValue] = useState<T>(value);

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return (): void => {
      clearTimeout(timer);
    };
  }, [value, delay]);

  return debouncedValue;
}
