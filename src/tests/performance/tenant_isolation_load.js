/**
 * Tenant Isolation Load Test — Verify one tenant's load does not degrade another.
 *
 * Scenario:
 *   1. Run 50 VUs for Tenant A (light background load) for entire test
 *   2. Establish baseline p95 for Tenant A in first 2 minutes
 *   3. Apply 200 VUs heavy load for Tenant B for 3 minutes
 *   4. Measure Tenant A p95 during Tenant B load
 *   5. Verify Tenant A p95 does not degrade > 20% from baseline
 *
 * SLO: Tenant A p95 variance during Tenant B load <= 20% of baseline
 *
 * Env vars:
 *   BASE_URL     — API Gateway base URL
 *   TENANT_A_TOKEN — Bearer token for Tenant A
 *   TENANT_B_TOKEN — Bearer token for Tenant B
 *   TENANT_A_ID  — Tenant A UUID
 *   TENANT_B_ID  — Tenant B UUID
 */

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

// Per-tenant metrics for isolation verification
const tenantADuration       = new Trend('tenant_a_duration', true);
const tenantBDuration       = new Trend('tenant_b_duration', true);
const tenantABaselineDur    = new Trend('tenant_a_baseline_duration', true);
const tenantAUnderLoadDur   = new Trend('tenant_a_under_load_duration', true);
const tenantAErrors         = new Rate('tenant_a_error_rate');
const tenantBErrors         = new Rate('tenant_b_error_rate');
const totalRequests         = new Counter('isolation_total_requests');

export const options = {
  scenarios: {
    // Tenant A: constant 50 VUs throughout entire test
    tenant_a_baseline: {
      executor: 'constant-vus',
      vus: 50,
      duration: '7m',
      env: { ACTIVE_TENANT: 'A' },
      tags: { tenant: 'tenant_a' },
    },
    // Tenant B: ramp up after Tenant A baseline is established (2m offset)
    tenant_b_heavy_load: {
      executor: 'ramping-vus',
      startTime: '2m',  // starts after Tenant A baseline period
      startVUs: 0,
      stages: [
        { duration: '30s', target: 200 },  // ramp to heavy load
        { duration: '3m',  target: 200 },  // hold heavy load
        { duration: '30s', target: 0   },  // ramp down
      ],
      env: { ACTIVE_TENANT: 'B' },
      tags: { tenant: 'tenant_b' },
    },
  },
  thresholds: {
    // Tenant A must not degrade under Tenant B load
    'tenant_a_duration':          ['p(95)<250'],  // 200ms SLO + 25% buffer
    'tenant_a_baseline_duration': ['p(95)<200'],  // baseline SLO
    'tenant_a_under_load_duration': ['p(95)<240'], // max 20% degradation over 200ms baseline
    'tenant_a_error_rate':        ['rate<0.001'],
    // Tenant B thresholds (separate — its own load)
    'tenant_b_duration':          ['p(95)<500'],
    'tenant_b_error_rate':        ['rate<0.001'],
    'http_req_failed':            ['rate<0.001'],
  },
};

const BASE_URL      = __ENV.BASE_URL       || 'http://localhost:8080';
const TENANT_A_TOKEN  = __ENV.TENANT_A_TOKEN || 'dev-perf-token-a';
const TENANT_B_TOKEN  = __ENV.TENANT_B_TOKEN || 'dev-perf-token-b';
const TENANT_A_ID   = __ENV.TENANT_A_ID    || '00000000-0000-0000-0000-000000000001';
const TENANT_B_ID   = __ENV.TENANT_B_ID    || '00000000-0000-0000-0000-000000000002';

function headersFor(tenant) {
  return {
    'Content-Type': 'application/json',
    'Accept': 'application/x-msgpack',
    'Authorization': `Bearer ${tenant === 'A' ? TENANT_A_TOKEN : TENANT_B_TOKEN}`,
    'X-Tenant-Id': tenant === 'A' ? TENANT_A_ID : TENANT_B_ID,
  };
}

// Test phase: first 2 minutes = baseline, after 2 minutes = "under load" period
const TEST_START = Date.now();
const BASELINE_PERIOD_MS = 120000; // 2 minutes

function isBaseline() {
  return (Date.now() - TEST_START) < BASELINE_PERIOD_MS;
}

export function setup() {
  return { baseURL: BASE_URL };
}

export default function (data) {
  const activeTenant = __ENV.ACTIVE_TENANT || 'A';
  const headers = headersFor(activeTenant);
  const baseline = isBaseline();

  // Mixed read operations representative of both tenants
  const endpoints = [
    '/v1/users/me',
    '/v1/incidents?limit=10',
    '/v1/roles',
    '/v1/groups',
  ];
  const endpoint = endpoints[Math.floor(Math.random() * endpoints.length)];

  group(`tenant_${activeTenant}_requests`, () => {
    const res = http.get(`${data.baseURL}${endpoint}`, {
      headers: headers,
      tags: { tenant: `tenant_${activeTenant}`, baseline: baseline ? 'yes' : 'no' },
    });

    totalRequests.add(1);

    const ok = check(res, {
      [`tenant_${activeTenant}: not 5xx`]:        (r) => r.status < 500,
      [`tenant_${activeTenant}: response < 500ms`]: (r) => r.timings.duration < 500,
    });

    if (activeTenant === 'A') {
      tenantADuration.add(res.timings.duration);
      tenantAErrors.add(!ok || res.status >= 500);
      if (baseline) {
        tenantABaselineDur.add(res.timings.duration);
      } else {
        tenantAUnderLoadDur.add(res.timings.duration);
      }
    } else {
      tenantBDuration.add(res.timings.duration);
      tenantBErrors.add(!ok || res.status >= 500);
    }
  });

  // Think time varies: Tenant A is lighter, Tenant B hammers harder
  if (activeTenant === 'B') {
    sleep(0.05);
  } else {
    sleep(Math.random() * 0.5 + 0.2);
  }
}

export function teardown(_data) {
  console.log('Tenant isolation test completed.');
}

export function handleSummary(data) {
  const aBaseline = data.metrics['tenant_a_baseline_duration']
    ? data.metrics['tenant_a_baseline_duration'].values['p(95)']
    : null;
  const aUnderLoad = data.metrics['tenant_a_under_load_duration']
    ? data.metrics['tenant_a_under_load_duration'].values['p(95)']
    : null;

  let isolationStatus = 'unknown';
  if (aBaseline && aUnderLoad) {
    const degradationPct = ((aUnderLoad - aBaseline) / aBaseline) * 100;
    isolationStatus = degradationPct <= 20
      ? `PASS — Tenant A p95 degraded only ${degradationPct.toFixed(1)}% under Tenant B load (threshold: 20%)`
      : `FAIL — Tenant A p95 degraded ${degradationPct.toFixed(1)}% under Tenant B load (threshold: 20%) — NOISY NEIGHBOR DETECTED`;
  }

  const summary = {
    ...data,
    isolation_analysis: {
      tenant_a_baseline_p95_ms:    aBaseline,
      tenant_a_under_load_p95_ms:  aUnderLoad,
      isolation_status:            isolationStatus,
    },
  };

  return {
    stdout: textSummary(data, { indent: '  ', enableColors: true }),
    'reports/tenant_isolation_summary.json': JSON.stringify(summary, null, 2),
  };
}
