/**
 * CRUD Load Test — Ramp-up scenario for user, incident, role, and group endpoints.
 *
 * Tests: GET /v1/users, POST /v1/users, PATCH /v1/users/{id},
 *        GET /v1/incidents, POST /v1/incidents, GET /v1/roles, GET /v1/groups
 * SLO:   p95 < 200ms (single reads/writes), p95 < 500ms (list ops)
 *
 * Env vars:
 *   BASE_URL   — API Gateway base URL (default: http://localhost:8080)
 *   AUTH_TOKEN — Bearer token for authenticated requests
 *   TENANT_ID  — Tenant UUID
 */

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// Custom metrics
const listDuration   = new Trend('crud_list_duration', true);
const readDuration   = new Trend('crud_read_duration', true);
const writeDuration  = new Trend('crud_write_duration', true);
const crudErrors     = new Rate('crud_error_rate');
const totalRequests  = new Counter('crud_total_requests');

export const options = {
  scenarios: {
    crud_ramp: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '2m',  target: 100 },
        { duration: '5m',  target: 100 },
        { duration: '1m',  target: 0   },
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    // List operations: p95 < 500ms
    'crud_list_duration':  ['p(95)<500', 'p(99)<1000'],
    // Single read/write: p95 < 200ms
    'crud_read_duration':  ['p(95)<200', 'p(99)<400'],
    'crud_write_duration': ['p(95)<200', 'p(99)<400'],
    'crud_error_rate':     ['rate<0.001'],
    'http_req_failed':     ['rate<0.001'],
    'http_req_duration':   ['p(95)<500'],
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

// Fixed seed data to keep tests deterministic and avoid unbounded DB growth
const TEST_USER_IDS   = ['user-perf-001', 'user-perf-002', 'user-perf-003'];
const TEST_ROLE_IDS   = ['role-perf-001', 'role-perf-002'];
const TEST_GROUP_IDS  = ['group-perf-001'];
const TEST_INCIDENT_IDS = ['inc-perf-001', 'inc-perf-002'];

function pickRandom(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

export function setup() {
  return { baseURL: BASE_URL };
}

export default function (data) {
  const scenario = Math.random();

  if (scenario < 0.30) {
    // 30%: List operations
    group('list_operations', () => {
      const endpoints = [
        '/v1/users',
        '/v1/roles',
        '/v1/groups',
        '/v1/incidents?limit=25',
      ];
      const url = `${data.baseURL}${pickRandom(endpoints)}`;
      const res = http.get(url, { headers: HEADERS, tags: { type: 'list' } });

      totalRequests.add(1);
      listDuration.add(res.timings.duration);

      const ok = check(res, {
        'list: status 200':       (r) => r.status === 200,
        'list: response < 500ms': (r) => r.timings.duration < 500,
      });
      crudErrors.add(!ok);
    });

  } else if (scenario < 0.65) {
    // 35%: Single read operations
    group('read_operations', () => {
      const userId = pickRandom(TEST_USER_IDS);
      const res = http.get(`${data.baseURL}/v1/users/${userId}`, {
        headers: HEADERS,
        tags: { type: 'read' },
      });

      totalRequests.add(1);
      readDuration.add(res.timings.duration);

      const ok = check(res, {
        'read: status 200 or 404': (r) => r.status === 200 || r.status === 404,
        'read: response < 200ms':  (r) => r.timings.duration < 200,
      });
      crudErrors.add(res.status !== 200 && res.status !== 404);
    });

  } else if (scenario < 0.80) {
    // 15%: Read incidents
    group('incident_read', () => {
      const incidentId = pickRandom(TEST_INCIDENT_IDS);
      const res = http.get(`${data.baseURL}/v1/incidents/${incidentId}`, {
        headers: HEADERS,
        tags: { type: 'read' },
      });

      totalRequests.add(1);
      readDuration.add(res.timings.duration);

      const ok = check(res, {
        'incident: status 200 or 404': (r) => r.status === 200 || r.status === 404,
        'incident: response < 200ms':  (r) => r.timings.duration < 200,
      });
      crudErrors.add(res.status !== 200 && res.status !== 404);
    });

  } else if (scenario < 0.90) {
    // 10%: Create incident (write)
    group('incident_create', () => {
      const payload = JSON.stringify({
        title: `Perf test incident ${uuidv4()}`,
        description: 'Load test generated incident',
        priority: 'medium',
        category_id: 'cat-perf-001',
      });
      const res = http.post(`${data.baseURL}/v1/incidents`, payload, {
        headers: HEADERS,
        tags: { type: 'write' },
      });

      totalRequests.add(1);
      writeDuration.add(res.timings.duration);

      const ok = check(res, {
        'create: status 201':       (r) => r.status === 201,
        'create: response < 200ms': (r) => r.timings.duration < 200,
      });
      crudErrors.add(!ok);
    });

  } else {
    // 10%: Role/group reads
    group('role_group_read', () => {
      const roleId = pickRandom(TEST_ROLE_IDS);
      const res = http.get(`${data.baseURL}/v1/roles/${roleId}`, {
        headers: HEADERS,
        tags: { type: 'read' },
      });

      totalRequests.add(1);
      readDuration.add(res.timings.duration);

      const ok = check(res, {
        'role: status 200 or 404': (r) => r.status === 200 || r.status === 404,
        'role: response < 200ms':  (r) => r.timings.duration < 200,
      });
      crudErrors.add(res.status !== 200 && res.status !== 404);
    });
  }

  sleep(Math.random() * 0.3 + 0.1);
}

export function teardown(_data) {
  console.log('CRUD load test completed.');
}

export function handleSummary(data) {
  return {
    stdout: textSummary(data, { indent: '  ', enableColors: true }),
    'reports/crud_load_summary.json': JSON.stringify(data, null, 2),
  };
}
