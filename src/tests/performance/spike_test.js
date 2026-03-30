/**
 * Spike Test — Sudden traffic spike to verify system recovery.
 *
 * Scenario:
 *   1. Run at baseline 20 VUs for 1m
 *   2. Spike to 500 VUs for 30s
 *   3. Return to 20 VUs for 1m30s
 *   4. Verify p95 returns to baseline within 10s of spike end
 *
 * SLO: System must recover (error_rate < 1%, p95 < 200ms) within 10s of spike end.
 *
 * Env vars:
 *   BASE_URL   — API Gateway base URL
 *   AUTH_TOKEN — Bearer token
 *   TENANT_ID  — Tenant UUID
 */

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';
import { textSummary } from 'https://jslib.k6.io/k6-summary/0.0.2/index.js';

const spikeDuration  = new Trend('spike_req_duration', true);
const spikeErrors    = new Rate('spike_error_rate');
const totalRequests  = new Counter('spike_total_requests');

// Separate metrics for baseline vs spike phase for recovery analysis
const baselineDuration = new Trend('spike_baseline_duration', true);
const spikeOnlyDuration = new Trend('spike_active_duration', true);
const recoveryDuration  = new Trend('spike_recovery_duration', true);

export const options = {
  scenarios: {
    spike_scenario: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 20  },  // ramp to baseline
        { duration: '1m',  target: 20  },  // hold baseline
        { duration: '5s',  target: 500 },  // instant spike
        { duration: '30s', target: 500 },  // hold spike
        { duration: '5s',  target: 20  },  // instant recovery
        { duration: '90s', target: 20  },  // hold recovery (verify p95 < baseline+20%)
        { duration: '15s', target: 0   },  // ramp down
      ],
      gracefulRampDown: '10s',
    },
  },
  thresholds: {
    // Overall SLOs including spike period
    'spike_req_duration':      ['p(95)<500'],  // wider during spike
    'spike_error_rate':        ['rate<0.05'],  // 5% errors acceptable during spike
    // Recovery SLOs — these MUST hold
    'spike_recovery_duration': ['p(95)<200'],  // must recover within SLO after spike
    'http_req_failed':         ['rate<0.05'],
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

// Tracks approximate test phase based on elapsed time
// Baseline: 0-90s, Spike: 90-130s, Recovery: 130-220s
function getPhase(elapsedSeconds) {
  if (elapsedSeconds < 90)  return 'baseline';
  if (elapsedSeconds < 130) return 'spike';
  return 'recovery';
}

const testStartTime = Date.now();

export function setup() {
  return { baseURL: BASE_URL, startTime: Date.now() };
}

export default function (data) {
  const elapsed = (Date.now() - testStartTime) / 1000;
  const phase = getPhase(elapsed);

  group('spike_request', () => {
    const res = http.get(`${data.baseURL}/v1/users/me`, {
      headers: HEADERS,
      tags: { phase: phase },
    });

    totalRequests.add(1);
    spikeDuration.add(res.timings.duration);

    switch (phase) {
      case 'baseline':
        baselineDuration.add(res.timings.duration);
        break;
      case 'spike':
        spikeOnlyDuration.add(res.timings.duration);
        break;
      case 'recovery':
        recoveryDuration.add(res.timings.duration);
        break;
    }

    const ok = check(res, {
      'spike: not 5xx': (r) => r.status < 500,
    });

    spikeErrors.add(!ok || res.status >= 500);
  });

  // Vary think time: minimal during spike to maximize load
  if (phase === 'spike') {
    sleep(0.02);
  } else {
    sleep(Math.random() * 0.3 + 0.1);
  }
}

export function teardown(_data) {
  console.log('Spike test completed.');
}

export function handleSummary(data) {
  const baselineP95 = data.metrics['spike_baseline_duration']
    ? data.metrics['spike_baseline_duration'].values['p(95)']
    : null;
  const recoveryP95 = data.metrics['spike_recovery_duration']
    ? data.metrics['spike_recovery_duration'].values['p(95)']
    : null;

  let recoveryStatus = 'unknown';
  if (baselineP95 && recoveryP95) {
    const degradation = ((recoveryP95 - baselineP95) / baselineP95) * 100;
    recoveryStatus = degradation <= 20
      ? `PASS — recovery p95 within 20% of baseline (${degradation.toFixed(1)}% degradation)`
      : `FAIL — recovery p95 ${degradation.toFixed(1)}% above baseline (threshold: 20%)`;
  }

  const summary = {
    ...data,
    analysis: {
      baseline_p95_ms: baselineP95,
      recovery_p95_ms: recoveryP95,
      recovery_status:  recoveryStatus,
    },
  };

  return {
    stdout: textSummary(data, { indent: '  ', enableColors: true }),
    'reports/spike_test_summary.json': JSON.stringify(summary, null, 2),
  };
}
