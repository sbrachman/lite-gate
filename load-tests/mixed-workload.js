import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { randomIntBetween, randomItem } from 'https://jslib.k6.io/k6-utils/1.2.0/index.js';

// Custom metrics
const sdkEvaluations = new Counter('sdk_evaluations');
const apiOperations = new Counter('api_operations');
const overallErrors = new Rate('overall_errors');
const p95Duration = new Trend('p95_duration', true);

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const SDK_KEY = __ENV.SDK_KEY || 'sdk_staging_test123';
const USER_EMAIL = __ENV.USER_EMAIL || 'loadtest@example.com';
const USER_PASSWORD = __ENV.USER_PASSWORD || 'LoadTest123!';

// Realistic traffic distribution:
// - 90% SDK evaluations (read-heavy, high volume)
// - 8% Flag list/read operations
// - 2% Flag write operations
export const options = {
  scenarios: {
    // SDK evaluation traffic (main production load)
    sdk_evaluations: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 50 },
        { duration: '2m', target: 200 },
        { duration: '3m', target: 200 },
        { duration: '1m', target: 50 },
        { duration: '30s', target: 0 },
      ],
      gracefulRampDown: '30s',
      exec: 'sdkEvaluation',
    },
    // API read traffic (dashboard users)
    api_reads: {
      executor: 'constant-arrival-rate',
      rate: 10,
      timeUnit: '1s',
      duration: '5m',
      preAllocatedVUs: 20,
      maxVUs: 50,
      exec: 'apiRead',
      startTime: '30s',
    },
    // API write traffic (configuration changes)
    api_writes: {
      executor: 'constant-arrival-rate',
      rate: 2,
      timeUnit: '1s',
      duration: '5m',
      preAllocatedVUs: 5,
      maxVUs: 10,
      exec: 'apiWrite',
      startTime: '30s',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<200', 'p(99)<500'],
    http_req_failed: ['rate<0.02'],
    overall_errors: ['rate<0.02'],
    'http_req_duration{scenario:sdk_evaluations}': ['p(95)<50'],
  },
};

// User contexts for SDK evaluation
const userContexts = [
  { key: 'user-1', attributes: { email: 'alice@company.com', plan: 'enterprise' } },
  { key: 'user-2', attributes: { email: 'bob@gmail.com', plan: 'free' } },
  { key: 'user-3', attributes: { email: 'carol@beta.com', beta: true } },
  { key: 'user-4', attributes: { email: 'dave@internal.net', internal: true } },
  { key: 'user-5', attributes: { email: 'eve@startup.io', plan: 'starter' } },
  { key: 'user-6', attributes: { email: 'frank@company.com', plan: 'enterprise' } },
  { key: 'user-7', attributes: { email: 'grace@gmail.com', plan: 'pro' } },
  { key: 'user-8', attributes: { email: 'henry@beta.com', beta: true } },
];

const flagKeys = [
  'new-checkout-flow',
  'beta-dashboard',
  'feature-x',
  'banner-color',
  'timeout-ms',
];

// Shared setup data
let setupData = {};

export function setup() {
  // Auth for API operations
  const loginPayload = JSON.stringify({
    email: USER_EMAIL,
    password: USER_PASSWORD,
  });

  let res = http.post(`${BASE_URL}/auth/login`, loginPayload, {
    headers: { 'Content-Type': 'application/json' },
  });

  if (res.status !== 200) {
    const registerPayload = JSON.stringify({
      email: USER_EMAIL,
      password: USER_PASSWORD,
      name: 'Load Test User',
    });
    res = http.post(`${BASE_URL}/auth/register`, registerPayload, {
      headers: { 'Content-Type': 'application/json' },
    });
  }

  const authData = res.status === 200 || res.status === 201 ? JSON.parse(res.body) : {};
  const token = authData.token;

  // Get org and project
  let orgId, projectId, stagingEnvId;

  if (token) {
    const orgRes = http.get(`${BASE_URL}/api/v1/organizations`, {
      headers: { 'Authorization': `Bearer ${token}` },
    });
    const orgs = JSON.parse(orgRes.body);
    orgId = orgs[0]?.id;

    // Create test project
    const projectPayload = JSON.stringify({
      name: `Mixed Load Test ${Date.now()}`,
      key: `mixed-load-${Date.now()}`,
      organizationId: orgId,
    });
    const projectRes = http.post(`${BASE_URL}/api/v1/projects`, projectPayload, {
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
    });
    const project = JSON.parse(projectRes.body);
    projectId = project.id;

    // Get staging env
    const envsRes = http.get(`${BASE_URL}/api/v1/projects/${projectId}/environments`, {
      headers: { 'Authorization': `Bearer ${token}` },
    });
    const envs = JSON.parse(envsRes.body);
    stagingEnvId = envs.find(e => e.key === 'staging')?.id;

    // Create some test flags
    for (let i = 0; i < 5; i++) {
      const flagPayload = JSON.stringify({
        name: `Test Flag ${i}`,
        key: `test-flag-${i}`,
        type: 'boolean',
        defaultValue: false,
      });
      const flagRes = http.post(`${BASE_URL}/api/v1/projects/${projectId}/flags`, flagPayload, {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json',
        },
      });
      const flag = JSON.parse(flagRes.body);

      // Enable flag
      http.post(
        `${BASE_URL}/api/v1/flags/${flag.id}/toggle/${stagingEnvId}`,
        JSON.stringify({ enabled: true }),
        { headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' } }
      );
    }
  }

  return { token, orgId, projectId, stagingEnvId };
}

// SDK Evaluation scenario - simulates real client SDK traffic
export function sdkEvaluation() {
  const userContext = randomItem(userContexts);
  const flagKey = randomItem(flagKeys);

  const evalPayload = JSON.stringify({
    flagKey: flagKey,
    context: {
      entities: {
        user: userContext
      }
    }
  });

  const res = http.post(`${BASE_URL}/sdk/v1/evaluate`, evalPayload, {
    headers: {
      'X-SDK-Key': SDK_KEY,
      'Content-Type': 'application/json',
    },
    tags: { name: 'sdk_evaluate' },
  });

  const success = check(res, {
    'sdk eval 200': (r) => r.status === 200,
    'sdk eval < 50ms': (r) => r.timings.duration < 50,
  });

  sdkEvaluations.add(1);
  p95Duration.add(res.timings.duration);
  overallErrors.add(success ? 0 : 1);

  sleep(randomIntBetween(10, 100) / 1000);
}

// API Read scenario - simulates dashboard users viewing data
export function apiRead(data) {
  // const data = setupData;
  if (!data.token) return;

  const headers = {
    'Authorization': `Bearer ${data.token}`,
    'Content-Type': 'application/json',
  };

  group('API Reads', function () {
    // List flags (most common read)
    const listRes = http.get(
      `${BASE_URL}/api/v1/projects/${data.projectId}/flags`,
      { headers, tags: { name: 'list_flags' } }
    );

    check(listRes, {
      'list flags 200': (r) => r.status === 200,
    });

    // Get single flag detail
    if (listRes.status === 200) {
      const flags = JSON.parse(listRes.body);
      if (flags.length > 0) {
        const flag = randomItem(flags);
        const detailRes = http.get(
          `${BASE_URL}/api/v1/flags/${flag.id}`,
          { headers, tags: { name: 'get_flag' } }
        );

        check(detailRes, {
          'get flag 200': (r) => r.status === 200,
        });
      }
    }

    // List environments
    http.get(
      `${BASE_URL}/api/v1/projects/${data.projectId}/environments`,
      { headers, tags: { name: 'list_envs' } }
    );
  });

  apiOperations.add(1);
  sleep(0.5 + Math.random());
}

// API Write scenario - simulates configuration changes
export function apiWrite(data) {
  // const data = setupData;
  if (!data.token) return;

  const headers = {
    'Authorization': `Bearer ${data.token}`,
    'Content-Type': 'application/json',
  };

  const uid = `${__VU}-${Date.now()}`;

  group('API Writes', function () {
    // Create flag
    const createPayload = JSON.stringify({
      name: `Load Flag ${uid}`,
      key: `load-${uid}`,
      type: 'boolean',
      defaultValue: false,
    });

    const createRes = http.post(
      `${BASE_URL}/api/v1/projects/${data.projectId}/flags`,
      createPayload,
      { headers, tags: { name: 'create_flag' } }
    );

    if (createRes.status === 201) {
      const flag = JSON.parse(createRes.body);

      // Toggle flag
      http.post(
        `${BASE_URL}/api/v1/flags/${flag.id}/toggle/${data.stagingEnvId}`,
        JSON.stringify({ enabled: true }),
        { headers, tags: { name: 'toggle_flag' } }
      );

      // Update flag
      http.put(
        `${BASE_URL}/api/v1/flags/${flag.id}`,
        JSON.stringify({ name: `Updated ${uid}` }),
        { headers, tags: { name: 'update_flag' } }
      );

      // Delete flag
      http.del(
        `${BASE_URL}/api/v1/flags/${flag.id}`,
        null,
        { headers, tags: { name: 'delete_flag' } }
      );
    }
  });

  apiOperations.add(1);
  sleep(1 + Math.random() * 2);
}

export function handleSummary(data) {
  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    'load-tests/results/mixed-workload.json': JSON.stringify(data, null, 2),
  };
}

function textSummary(data, opts) {
  const indent = opts.indent || '';
  let out = '';

  out += '\n=== Mixed Workload Test Summary ===\n\n';

  out += 'SDK Evaluations:\n';
  out += `${indent}Total: ${data.metrics.sdk_evaluations?.values?.count || 0}\n`;

  out += '\nAPI Operations:\n';
  out += `${indent}Total: ${data.metrics.api_operations?.values?.count || 0}\n`;

  out += '\nResponse Times:\n';
  if (data.metrics.http_req_duration) {
    const d = data.metrics.http_req_duration.values;
    out += `${indent}p50: ${d.p50?.toFixed(2)}ms\n`;
    out += `${indent}p95: ${d.p95?.toFixed(2)}ms\n`;
    out += `${indent}p99: ${d.p99?.toFixed(2)}ms\n`;
  }

  out += '\nError Rate:\n';
  out += `${indent}${((data.metrics.overall_errors?.values?.rate || 0) * 100).toFixed(2)}%\n`;

  return out;
}
