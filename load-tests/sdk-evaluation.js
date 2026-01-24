import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Rate, Counter, Trend } from 'k6/metrics';

// Custom metrics
const evaluationDuration = new Trend('evaluation_duration', true);
const evaluationErrors = new Rate('evaluation_errors');
const evaluationCount = new Counter('evaluation_count');

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const SDK_KEY = __ENV.SDK_KEY || 'sdk_staging_test123';

// Test options
export const options = {
  stages: [
    { duration: '30s', target: 10 },   // Ramp up to 10 users
    { duration: '1m', target: 50 },    // Ramp up to 50 users
    { duration: '2m', target: 100 },   // Ramp up to 100 users
    { duration: '2m', target: 100 },   // Hold at 100 users
    { duration: '1m', target: 50 },    // Ramp down to 50
    { duration: '30s', target: 0 },    // Ramp down to 0
  ],
  thresholds: {
    http_req_duration: ['p(95)<100', 'p(99)<200'],
    http_req_failed: ['rate<0.01'],
    evaluation_errors: ['rate<0.01'],
  },
};

// Test data - realistic user contexts
const userContexts = [
  { key: 'user-1', attributes: { email: 'alice@company.com', plan: 'enterprise', country: 'US' } },
  { key: 'user-2', attributes: { email: 'bob@gmail.com', plan: 'free', country: 'UK' } },
  { key: 'user-3', attributes: { email: 'carol@beta.com', plan: 'pro', beta: true } },
  { key: 'user-4', attributes: { email: 'dave@internal.net', plan: 'enterprise', internal: true } },
  { key: 'user-5', attributes: { email: 'eve@startup.io', plan: 'starter', country: 'CA' } },
];

const flagKeys = [
  'new-checkout-flow',
  'beta-dashboard',
  'feature-x',
  'banner-color',
  'timeout-ms',
];

export function setup() {
  // Verify SDK key works
  const testPayload = JSON.stringify({
    flagKey: 'test-flag',
    context: {
      entities: {
        user: { key: 'setup-user', attributes: {} }
      }
    }
  });

  const res = http.post(`${BASE_URL}/sdk/v1/evaluate`, testPayload, {
    headers: {
      'X-SDK-Key': SDK_KEY,
      'Content-Type': 'application/json',
    },
  });

  if (res.status === 401) {
    console.error('SDK key authentication failed. Please provide a valid SDK_KEY.');
    console.error('Set SDK_KEY environment variable or update the default in the script.');
  }

  return { startTime: new Date().toISOString() };
}

export default function () {
  const userContext = userContexts[Math.floor(Math.random() * userContexts.length)];
  const flagKey = flagKeys[Math.floor(Math.random() * flagKeys.length)];

  group('SDK Evaluation', function () {
    // Single flag evaluation
    const evalPayload = JSON.stringify({
      flagKey: flagKey,
      context: {
        entities: {
          user: userContext
        }
      }
    });

    const evalRes = http.post(`${BASE_URL}/sdk/v1/evaluate`, evalPayload, {
      headers: {
        'X-SDK-Key': SDK_KEY,
        'Content-Type': 'application/json',
      },
      tags: { name: 'evaluate_single' },
    });

    const evalSuccess = check(evalRes, {
      'status is 200': (r) => r.status === 200,
      'has flagKey': (r) => r.status === 200 && JSON.parse(r.body).flagKey !== undefined,
      'has value': (r) => r.status === 200 && JSON.parse(r.body).value !== undefined,
      'response time < 100ms': (r) => r.timings.duration < 100,
    });

    evaluationDuration.add(evalRes.timings.duration);
    evaluationCount.add(1);

    if (!evalSuccess) {
      if (evalRes.status !== 200) {
        console.log(`Request failed: ${evalRes.status} ${evalRes.body}`);
      }
      evaluationErrors.add(1);
    } else {
      evaluationErrors.add(0);
    }
  });

  group('Batch Evaluation', function () {
    // Batch flag evaluation
    const batchPayload = JSON.stringify({
      flagKeys: flagKeys.slice(0, 3),
      context: {
        entities: {
          user: userContext
        }
      }
    });

    const batchRes = http.post(`${BASE_URL}/sdk/v1/evaluate/batch`, batchPayload, {
      headers: {
        'X-SDK-Key': SDK_KEY,
        'Content-Type': 'application/json',
      },
      tags: { name: 'evaluate_batch' },
    });

    check(batchRes, {
      'batch status is 200': (r) => r.status === 200,
      'batch response time < 200ms': (r) => r.timings.duration < 200,
    });
  });

  // Small random delay between requests
  sleep(Math.random() * 0.1);
}

import { htmlReport } from "https://raw.githubusercontent.com/benc-uk/k6-reporter/main/dist/bundle.js";
import { textSummary } from "https://jslib.k6.io/k6-summary/0.0.2/index.js";

export function handleSummary(data) {
  return {
    "load-tests/results/summary.html": htmlReport(data),
    stdout: textSummary(data, { indent: " ", enableColors: true }),
  };
}

export function teardown(data) {
  console.log(`Load test completed. Started at: ${data.startTime}`);
}
