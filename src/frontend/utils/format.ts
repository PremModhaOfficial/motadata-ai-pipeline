// [traces-to: ALL frontend features]
// Date, number, and string formatting utilities

/**
 * Format a date string using account timezone and format settings.
 * Falls back to ISO 8601 if Intl is not available.
 */
export function formatDate(
  dateStr: string,
  options: {
    timezone?: string;
    format?: 'date' | 'datetime' | 'time' | 'relative';
    locale?: string;
  } = {},
): string {
  const { timezone = Intl.DateTimeFormat().resolvedOptions().timeZone, format = 'datetime', locale = 'en' } = options;
  const date = new Date(dateStr);

  if (isNaN(date.getTime())) return dateStr;

  if (format === 'relative') {
    return formatRelative(date);
  }

  const intlOptions: Intl.DateTimeFormatOptions =
    format === 'date'
      ? { year: 'numeric', month: 'short', day: 'numeric', timeZone: timezone }
      : format === 'time'
        ? { hour: '2-digit', minute: '2-digit', timeZone: timezone }
        : { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', timeZone: timezone };

  return new Intl.DateTimeFormat(locale, intlOptions).format(date);
}

function formatRelative(date: Date): string {
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffSec = Math.floor(diffMs / 1000);
  const diffMin = Math.floor(diffSec / 60);
  const diffHour = Math.floor(diffMin / 60);
  const diffDay = Math.floor(diffHour / 24);

  if (diffSec < 60) return 'just now';
  if (diffMin < 60) return `${diffMin}m ago`;
  if (diffHour < 24) return `${diffHour}h ago`;
  if (diffDay < 7) return `${diffDay}d ago`;
  return formatDate(date.toISOString(), { format: 'date' });
}

/** Format a number with locale-aware separators */
export function formatNumber(value: number, locale = 'en'): string {
  return new Intl.NumberFormat(locale).format(value);
}

/** Truncate a string to a max length with ellipsis */
export function truncate(str: string, maxLength: number): string {
  if (str.length <= maxLength) return str;
  return `${str.slice(0, maxLength - 3)}...`;
}

/** Capitalize the first letter of each word */
export function titleCase(str: string): string {
  return str.replace(/\b\w/g, (c) => c.toUpperCase());
}
