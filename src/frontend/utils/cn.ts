// [traces-to: ALL frontend features]
// Tailwind class merging utility
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

/**
 * Merge Tailwind CSS classes with proper deduplication.
 * Uses clsx for conditional class logic + tailwind-merge for conflict resolution.
 * All class names must use the mdt- prefix.
 */
export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
