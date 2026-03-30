/**
 * Auth Load Test — Ramp-up scenario for authentication endpoints.
 *
 * Tests: POST /v1/auth/sign-in, POST /v1/auth/sign-out
 * SLO:   p95 < 150ms (auth category), error rate < 0.1%
 *
 * Env vars:
 *   BASE_URL      — API Gateway base URL (default: http://localhost:8080)
 *   TENANT_ID     — Tenant UUID for test requests
 *   TEST_EMAIL    — Test user email
 *   TEST_PASSWORD — Test user password
 */

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

// Custom metrics
const signInDuration   = new Trend('auth_sign_in_duration', true);
const signOutDuration  = new Trend('auth_sign_out_duration', true);
const authErrors       = new Rate('auth_error_rate');
const totalRequests    = new Counter('auth_total_requests');

export const options = {
  scenarios: {
    ramp_up: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m',  target: 50 },  // ramp to 50 VUs
        { duration: '2m',  target: 50 },  // hold steady
        { duration: '30s', target: 0  },  // ramp down
      ],
      gracefulRampDown: '15s',
    },
  },
  thresholds: {
    // SLO: authentication category — p95 < 150ms, p99 < 200ms, error < 0.1%
    'auth_sign_in_duration{scenario:ramp_up}': ['p(95)<150', 'p(99)<200'],
    'auth_sign_out_duration{scenario:ramp_up}': ['p(95)<150', 'p(99)<200'],
    'auth_error_rate': ['rate<0.001'],
    'http_req_failed': ['rate<0.001'],
    'http_req_duration': ['p(95)<200'],
  },
};

const BASE_URL   = __ENV.BASE_URL   || 'http://localhost:8080';
const TENANT_ID  = __ENV.TENANT_ID  || '00000000-0000-0000-0000-000000000001';
const EMAIL      = __ENV.TEST_EMAIL    || 'perf-test@motadata.dev';
const PASSWORD   = __ENV.TEST_PASSWORD || 'PerfTest@123!';

// MsgPack-encoded payloads are sent as application/x-msgpack.
// Since k6 lacks a native MsgPack encoder we send JSON to the gateway
// and note that the gateway accepts both (real gateway converts internally).
// For accurate wire-format testing, use k6 with the xk6-msgpack extension.
const HEADERS_PUBLIC = {
  'Content-Type': 'application/json',
  'Accept': 'application/x-msgpack',
  'X-Tenant-Id': TENANT_ID,
};

const HEADERS_AUTH = (token) => ({
  'Content-Type': 'application/json',
  'Accept': 'application/x-msgpack',
  'Authorization': `Bearer ${token}`,
  'X-Tenant-Id': TENANT_ID,
});

// Shared VU state
let sessionToken = null;

export function setup() {
  // Warm-up: perform one sign-in to validate connectivity before load starts
  const warmupPayload = JSON.stringify({ email: EMAIL, password: PASSWORD });
  const res = http.post(`${BASE_URL}/v1/auth/sign-in`, warmupPayload, {
    headers: HEADERS_PUBLIC,
    tags: { type: 'warmup' },
  });
  if (res.status !== 200) {
    console.warn(`Warm-up sign-in failed: status=${res.status} body=${res.body}`);
  }
  return { baseURL: BASE_URL, tenantID: TENANT_ID };
}

export default function (data) {
  group('auth_sign_in', () => {
    const payload = JSON.stringify({ email: EMAIL, password: PASSWORD });
    const res = http.post(`${data.baseURL}/v1/auth/sign-in`, payload, {
      headers: HEADERS_PUBLIC,
      tags: { endpoint: 'sign_in' },
    });

    totalRequests.add(1);
    signInDuration.add(res.timings.duration);

    const ok = check(res, {
      'sign-in: status 200':       (r) => r.status === 200,
      'sign-in: response < 200ms': (r) => r.timings.duration < 200,
      'sign-in: has body':         (r) => r.body && r.body.length > 0,
    });

    authErrors.add(!ok);

    // Extract token if present (JSON mode for perf env)
    if (res.status === 200) {
      try {
        const body = res.json();
        sessionToken = body.token || body.access_token || null;
      } catch (_) {
        // MsgPack response — token extraction skipped in binary mode
        sessionToken = 'perf-test-token';
      }
    }
  });

  sleep(0.5);

  // Only sign out if we have a session token
  if (sessionToken) {
    group('auth_sign_out', () => {
      const res = http.post(`${data.baseURL}/v1/auth/sign-out`, null, {
        headers: HEADERS_AUTH(sessionToken),
        tags: { endpoint: 'sign_out' },
      });

      totalRequests.add(1);
      signOutDuration.add(res.timings.duration);

      const ok = check(res, {
        'sign-out: status 204':       (r) => r.status === 204,
        'sign-out: response < 200ms': (r) => r.timings.duration < 200,
      });

      authErrors.add(!ok);
      sessionToken = null;
    });
  }

  sleep(Math.random() * 0.5 + 0.2);
}

export function teardown(_data) {
  console.log('Auth load test completed.');
}

export function handleSummary(data) {
  return {
    stdout: textSummary(data, { indent: '  ', enableColors: true }),
    'reports/auth_load_summary.json': JSON.stringify(data, null, 2),
  };
}
