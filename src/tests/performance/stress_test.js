/**
 * Stress Test — Find the breaking point by stepping VU count up to 1000.
 *
 * Strategy: Step from 50 VUs up to 1000 VUs in 4 stages.
 *           Record the stage where error rate exceeds 5% — that is the breaking point.
 * SLO gate: error_rate < 5%, p99 < 2000ms (generous — stress test, not SLO validation)
 *
 * Env vars:
 *   BASE_URL   — API Gateway base URL
 *   AUTH_TOKEN — Bearer token
 *   TENANT_ID  — Tenant UUID
 */

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Rate, Counter, Gauge } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

const reqDuration   = new Trend('stress_req_duration', true);
const errorRate     = new Rate('stress_error_rate');
const totalRequests = new Counter('stress_total_requests');
const activeVUs     = new Gauge('stress_active_vus');

export const options = {
  scenarios: {
    stress_steps: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 50   },  // Stage 1: warm-up
        { duration: '1m',  target: 50   },  // Stage 1: hold
        { duration: '30s', target: 200  },  // Stage 2: ramp
        { duration: '1m',  target: 200  },  // Stage 2: hold
        { duration: '30s', target: 500  },  // Stage 3: ramp
        { duration: '1m',  target: 500  },  // Stage 3: hold
        { duration: '30s', target: 1000 },  // Stage 4: ramp
        { duration: '1m',  target: 1000 },  // Stage 4: hold
        { duration: '30s', target: 0    },  // ramp down
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    // Stress test gates — intentionally wider than steady-state SLOs
    'stress_error_rate':    ['rate<0.05'],   // breaking point = >5% errors
    'stress_req_duration':  ['p(99)<2000'],
    'http_req_failed':      ['rate<0.05'],
  },
};

const BASE_URL  = __ENV.BASE_URL   || 'http://localhost:8080';
const TOKEN     = __ENV.AUTH_TOKEN || 'dev-perf-token';
const TENANT_ID = __ENV.TENANT_ID  || '00000000-0000-0000-0000-000000000001';

const HEADERS = {
  'Content-Type': 'application/json',
  'Accept': 'application/x-msgpack',
  'Authorization': `Bearer ${TOKEN}`,
  'X-Tenant-Id': TENANT_ID,
};

// Mixed workload representative of production traffic patterns
const ENDPOINTS = [
  { method: 'GET',  path: '/v1/incidents?limit=10',    weight: 30 },
  { method: 'GET',  path: '/v1/users/me',              weight: 20 },
  { method: 'GET',  path: '/v1/roles',                 weight: 15 },
  { method: 'GET',  path: '/v1/groups',                weight: 10 },
  { method: 'GET',  path: '/v1/categories',            weight: 10 },
  { method: 'GET',  path: '/v1/permissions',           weight: 10 },
  { method: 'GET',  path: '/v1/templates',             weight: 5  },
];

// Weighted random endpoint selection
function pickEndpoint() {
  const total = ENDPOINTS.reduce((s, e) => s + e.weight, 0);
  let rand = Math.random() * total;
  for (const ep of ENDPOINTS) {
    rand -= ep.weight;
    if (rand <= 0) return ep;
  }
  return ENDPOINTS[0];
}

export function setup() {
  return { baseURL: BASE_URL };
}

export default function (data) {
  activeVUs.add(1);

  const ep = pickEndpoint();
  let res;

  group('stress_mixed_workload', () => {
    if (ep.method === 'GET') {
      res = http.get(`${data.baseURL}${ep.path}`, {
        headers: HEADERS,
        tags: { endpoint: ep.path, method: ep.method },
      });
    } else {
      res = http.post(`${data.baseURL}${ep.path}`, null, {
        headers: HEADERS,
        tags: { endpoint: ep.path, method: ep.method },
      });
    }

    totalRequests.add(1);
    reqDuration.add(res.timings.duration);

    const ok = check(res, {
      'stress: not 5xx':          (r) => r.status < 500,
      'stress: response < 2000ms': (r) => r.timings.duration < 2000,
    });

    errorRate.add(!ok || res.status >= 500);
  });

  // Minimal think time to maximize throughput
  sleep(0.05);
}

export function teardown(_data) {
  console.log('Stress test completed. Review stress_error_rate metric to find breaking point.');
}

export function handleSummary(data) {
  // Identify the stage where errors exceeded threshold
  const errorRateValue = data.metrics['stress_error_rate']
    ? data.metrics['stress_error_rate'].values.rate
    : 0;

  const summary = {
    ...data,
    analysis: {
      breaking_point_reached: errorRateValue >= 0.05,
      final_error_rate: errorRateValue,
      recommendation: errorRateValue >= 0.05
        ? 'System broke under load — review gateway and NATS connection pool sizing'
        : 'System held under stress — consider increasing max VU target',
    },
  };

  return {
    stdout: textSummary(data, { indent: '  ', enableColors: true }),
    'reports/stress_test_summary.json': JSON.stringify(summary, null, 2),
  };
}
