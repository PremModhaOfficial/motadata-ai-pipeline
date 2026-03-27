// [traces-to: frontend-scaffold]
import i18next from 'i18next';
import { initReactI18next } from 'react-i18next';
import enCommon from '@/i18n/en/common.json';
import hiCommon from '@/i18n/hi/common.json';

export const SUPPORTED_LANGUAGES = ['en', 'hi'] as const;
export type SupportedLanguage = (typeof SUPPORTED_LANGUAGES)[number];

void i18next.use(initReactI18next).init({
  lng: 'en',
  fallbackLng: 'en',
  debug: import.meta.env.DEV,
  interpolation: {
    escapeValue: false, // React already escapes values
  },
  resources: {
    en: { common: enCommon },
    hi: { common: hiCommon },
  },
  defaultNS: 'common',
});

export const i18n = i18next;
