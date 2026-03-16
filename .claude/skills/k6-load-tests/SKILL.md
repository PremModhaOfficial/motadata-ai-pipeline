---
name: k6-load-tests
description: >
  k6 load testing script patterns for microservices. Covers basic script
  structure, ramping VU stages, check assertions, custom metrics with
  Trend/Counter, thresholds for p99 latency, per-tenant scenarios,
  authentication flow with JWT, JSON response parsing, and environment
  variables. Keywords: k6, load test, performance, VU, stages, threshold,
  check, Trend, Counter, scenario, JWT, stress test, soak test.
---

# k6 Load Tests

Standardizes performance testing across all microservices. The API Gateway's
HTTP endpoints use k6 scripts to validate latency SLOs, error rates, and
per-tenant isolation under load. NATS throughput and request-reply latency
are tested alongside API Gateway HTTP endpoints to ensure end-to-end
performance meets SLOs.

## When to Activate
- When writing load test scripts for API Gateway HTTP endpoints
- When testing NATS publish throughput and request-reply latency
- When defining performance thresholds and SLOs
- When testing per-tenant performance isolation
- When setting up authentication flows for load tests
- Used by: test-generator, simulated-sre, simulated-qa-engineer

## Basic Script Structure

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 20 },  // ramp up
    { duration: '1m',  target: 20 },  // steady state
    { duration: '30s', target: 0 },   // ramp down
  ],
  thresholds: {
    http_req_duration: ['p(99)<200'],
    http_req_failed: ['rate<0.01'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  const res = http.get(`${BASE_URL}/api/v1/health`);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 200ms': (r) => r.timings.duration < 200,
  });

  sleep(1);
}
```

## Test Type Stages

```javascript
// Smoke: { vus: 1, duration: '30s' }
// Load:  stages: [{ duration:'1m', target:50 }, { duration:'5m', target:50 }, { duration:'1m', target:0 }]
// Stress: stages: [{ duration:'2m', target:100 }, { duration:'5m', target:100 }, { duration:'2m', target:200 }, { duration:'5m', target:200 }, { duration:'2m', target:0 }]
// Soak:  stages: [{ duration:'2m', target:50 }, { duration:'30m', target:50 }, { duration:'2m', target:0 }]
```

## Check Assertions and JSON Parsing

```javascript
export default function () {
  const res = http.get(`${BASE_URL}/api/v1/users`);
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 200ms': (r) => r.timings.duration < 200,
  });
  const body = JSON.parse(res.body);
  check(body, {
    'has data array': (b) => Array.isArray(b.data),
    'items have id': (b) => b.data.every((item) => item.id !== undefined),
  });
}
```

## Custom Metrics

```javascript
import { Trend, Counter, Rate } from 'k6/metrics';
const loginDuration = new Trend('login_duration');
const usersCreated = new Counter('users_created');
const errorRate = new Rate('errors');

export default function () {
  const res = http.post(`${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ email: 'loadtest@example.com', password: 'testpass123' }),
    { headers: { 'Content-Type': 'application/json' } });
  loginDuration.add(res.timings.duration);
  if (res.status === 200) { usersCreated.add(1); errorRate.add(false); }
  else { errorRate.add(true); }
}
```

## Thresholds

```javascript
export const options = {
  thresholds: {
    // Built-in metrics
    http_req_duration: ['p(95)<150', 'p(99)<200'],
    http_req_failed: ['rate<0.01'],
    http_reqs: ['rate>100'],

    // Custom metrics
    login_duration: ['p(99)<500'],
    errors: ['rate<0.05'],

    // Per-endpoint thresholds using tags
    'http_req_duration{name:GetUser}': ['p(99)<100'],
    'http_req_duration{name:CreateUser}': ['p(99)<300'],
  },
};
```

## Per-Tenant Scenarios

```javascript
export const options = {
  scenarios: {
    tenant_a_browse: {
      executor: 'constant-vus', vus: 20, duration: '5m',
      exec: 'tenantABrowse', env: { TENANT_ID: __ENV.TENANT_A_ID },
    },
    tenant_b_heavy: {
      executor: 'ramping-vus', startVUs: 0,
      stages: [{ duration: '2m', target: 50 }, { duration: '3m', target: 50 }],
      exec: 'tenantBHeavy', env: { TENANT_ID: __ENV.TENANT_B_ID },
    },
  },
};

export function tenantABrowse() {
  const headers = { 'Authorization': `Bearer ${getTenantToken('A')}`, 'X-Tenant-ID': __ENV.TENANT_A_ID };
  const res = http.get(`${BASE_URL}/api/v1/users`, { headers, tags: { name: 'ListUsers' } });
  check(res, { 'status is 200': (r) => r.status === 200 });
  sleep(1);
}

export function tenantBHeavy() {
  const headers = { 'Authorization': `Bearer ${getTenantToken('B')}`, 'X-Tenant-ID': __ENV.TENANT_B_ID };
  const payload = JSON.stringify({ name: `user-${Date.now()}`, email: `u${Date.now()}@example.com` });
  const res = http.post(`${BASE_URL}/api/v1/users`, payload, {
    headers: { ...headers, 'Content-Type': 'application/json' }, tags: { name: 'CreateUser' },
  });
  check(res, { 'status is 201': (r) => r.status === 201 });
  sleep(0.5);
}
```

## Authentication Flow

```javascript
let cachedTokens = {};

export function getAuthToken(email, password) {
  if (cachedTokens[email]) { return cachedTokens[email]; }
  const res = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({ email, password }),
    { headers: { 'Content-Type': 'application/json' } });
  if (res.status !== 200) { console.error(`Login failed: ${res.status}`); return ''; }
  const token = JSON.parse(res.body).data.access_token;
  cachedTokens[email] = token;
  return token;
}

export default function () {
  const token = getAuthToken('loadtest@example.com', 'testpass123');
  const res = http.get(`${BASE_URL}/api/v1/users/me`, {
    headers: { 'Authorization': `Bearer ${token}` },
  });
  check(res, { 'authenticated': (r) => r.status === 200 });
}
```

## Environment Variables

```bash
k6 run -e BASE_URL=https://staging.example.com -e TENANT_A_ID=tenant-aaa-111 scripts/load/users.js
```

## NATS Throughput and Request-Reply Latency Testing

In addition to HTTP endpoint load testing, measure NATS performance to
ensure inter-service communication meets SLOs. Since all service-to-service
communication uses NATS, NATS throughput is a critical performance metric.

```javascript
// k6 xk6-nats extension for NATS load testing
import nats from 'k6/x/nats';

const nc = nats.connect(__ENV.NATS_URL || 'nats://localhost:4222');

export const options = {
  scenarios: {
    nats_publish_load: {
      executor: 'constant-vus', vus: 50, duration: '2m',
      exec: 'natsPublishLoad',
    },
    nats_request_reply_latency: {
      executor: 'constant-vus', vus: 20, duration: '2m',
      exec: 'natsRequestReplyLatency',
    },
  },
  thresholds: {
    'nats_publish_duration': ['p(99)<50'],      // 50ms publish latency
    'nats_request_reply_duration': ['p(99)<200'], // 200ms request-reply latency
  },
};

const natsPublishDuration = new Trend('nats_publish_duration');
const natsRequestReplyDuration = new Trend('nats_request_reply_duration');

export function natsPublishLoad() {
  const start = Date.now();
  const subject = `tenant.${__ENV.TENANT_A_ID}.orders.created`;
  nc.publish(subject, JSON.stringify({ order_id: `order-${Date.now()}` }));
  natsPublishDuration.add(Date.now() - start);
  sleep(0.1);
}

export function natsRequestReplyLatency() {
  const start = Date.now();
  const subject = `tenant.${__ENV.TENANT_A_ID}.order.query.get_by_id`;
  const reply = nc.request(subject, JSON.stringify({ order_id: 'order-1' }), 5000);
  natsRequestReplyDuration.add(Date.now() - start);
  check(reply, { 'reply received': (r) => r !== null });
  sleep(0.5);
}
```

Run with: `k6 run -e NATS_URL=nats://localhost:4222 -e TENANT_A_ID=tenant-aaa scripts/load/nats_perf.js`

## Common Mistakes

1. **No sleep between iterations** -- Without `sleep()`, k6 hammers the server unrealistically. Use `sleep(1)`.
2. **Hardcoded URLs and credentials** -- Always use `__ENV`. Never commit credentials in scripts.
3. **Ignoring threshold failures** -- Thresholds define SLOs. Failing thresholds mean the service does not meet requirements.
4. **Not tagging requests** -- Without `tags: { name: 'EndpointName' }`, slow endpoints hide behind fast ones.
5. **Caching tokens incorrectly** -- Token expiry causes cascading 401s. Implement refresh or use short durations.
6. **Only testing HTTP endpoints** -- Since all inter-service communication uses NATS, you must also load test NATS publish throughput and request-reply latency to get a complete performance picture.
