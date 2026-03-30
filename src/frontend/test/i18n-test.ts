// [traces-to: ALL frontend features]
// Test i18n instance — returns the key as the rendered value.
// This avoids coupling tests to specific translation strings.
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

const testI18n = i18n.createInstance();

void testI18n.use(initReactI18next).init({
  lng: 'en',
  fallbackLng: 'en',
  ns: ['common', 'auth', 'users', 'roles', 'incidents', 'sla', 'settings', 'categories', 'custom-fields', 'notifications', 'dashboard'],
  defaultNS: 'common',
  resources: {},
  interpolation: { escapeValue: false },
  react: { useSuspense: false },
  // Return the key itself when no translation is found — tests match on keys
  parseMissingKeyHandler: (key: string) => key,
  appendNamespaceToCIMode: false,
});

export default testI18n;
