/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Backend API base URL — e.g. http://localhost:8080 (NEVER hardcoded) */
  readonly VITE_API_URL: string;
  /** WebSocket server URL — e.g. ws://localhost:8080 */
  readonly VITE_WS_URL: string;
  /** Application title for browser tab */
  readonly VITE_APP_TITLE?: string;
  /** Environment name: dev | staging | prod */
  readonly VITE_ENVIRONMENT?: 'dev' | 'staging' | 'prod';
  /** AWS Cognito User Pool ID (staging/prod only) */
  readonly VITE_COGNITO_USER_POOL_ID?: string;
  /** AWS Cognito Client ID (staging/prod only) */
  readonly VITE_COGNITO_CLIENT_ID?: string;
  /** Feature flag: enable kanban view */
  readonly VITE_FEATURE_KANBAN?: string;
  /** Feature flag: enable collaboration features */
  readonly VITE_FEATURE_COLLABORATION?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
