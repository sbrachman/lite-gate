import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { SharedArray } from 'k6/data';
import { Rate, Trend } from 'k6/metrics';

// Custom metrics
const apiErrors = new Rate('api_errors');
const crudDuration = new Trend('crud_duration', true);

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const EMAIL = __ENV.USER_EMAIL || 'loadtest@example.com';
const PASSWORD = __ENV.USER_PASSWORD || 'LoadTest123!';

// Test options - lighter load for CRUD operations
export const options = {
  stages: [
    { duration: '15s', target: 5 },    // Ramp up to 5 users
    { duration: '30s', target: 20 },   // Ramp up to 20 users
    { duration: '1m', target: 50 },    // Hold at 50 users
    { duration: '30s', target: 20 },   // Ramp down
    { duration: '15s', target: 0 },    // Ramp down to 0
  ],
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    http_req_failed: ['rate<0.05'],
    api_errors: ['rate<0.05'],
  },
};

// Unique ID generator
let counter = 0;
function uniqueId() {
  return `${__VU}-${++counter}-${Date.now()}`;
}

export function setup() {
  // Register or login to get auth token
  const loginPayload = JSON.stringify({
    email: EMAIL,
    password: PASSWORD,
  });

  let res = http.post(`${BASE_URL}/auth/login`, loginPayload, {
    headers: { 'Content-Type': 'application/json' },
  });

  // If login fails, try to register
  if (res.status !== 200) {
    const registerPayload = JSON.stringify({
      email: EMAIL,
      password: PASSWORD,
      name: 'Load Test User',
    });
    res = http.post(`${BASE_URL}/auth/register`, registerPayload, {
      headers: { 'Content-Type': 'application/json' },
    });
  }

  if (res.status !== 200 && res.status !== 201) {
    console.error(`Auth failed: ${res.status} ${res.body}`);
    return { token: null };
  }

  const authData = JSON.parse(res.body);
  const token = authData.token;

  // Get organization
  const orgRes = http.get(`${BASE_URL}/api/v1/organizations`, {
    headers: { 'Authorization': `Bearer ${token}` },
  });
  const orgs = JSON.parse(orgRes.body);
  const orgId = orgs[0]?.id;

  // Create a test project
  const projectPayload = JSON.stringify({
    name: `Load Test Project ${Date.now()}`,
    key: `load-test-${Date.now()}`,
    organizationId: orgId,
  });
  const projectRes = http.post(`${BASE_URL}/api/v1/projects`, projectPayload, {
    headers: {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json',
    },
  });
  const project = JSON.parse(projectRes.body);

  // Get environments
  const envsRes = http.get(`${BASE_URL}/api/v1/projects/${project.id}/environments`, {
    headers: { 'Authorization': `Bearer ${token}` },
  });
  const envs = JSON.parse(envsRes.body);
  const stagingEnv = envs.find(e => e.key === 'staging');

  return {
    token,
    orgId,
    projectId: project.id,
    stagingEnvId: stagingEnv?.id,
  };
}

export default function (data) {
  if (!data.token) {
    console.error('No auth token available');
    return;
  }

  const headers = {
    'Authorization': `Bearer ${data.token}`,
    'Content-Type': 'application/json',
  };

  group('Flag CRUD Operations', function () {
    const uid = uniqueId();

    // CREATE flag
    const createPayload = JSON.stringify({
      name: `Load Test Flag ${uid}`,
      key: `load-flag-${uid}`,
      type: 'boolean',
      defaultValue: false,
    });

    const createRes = http.post(
      `${BASE_URL}/api/v1/projects/${data.projectId}/flags`,
      createPayload,
      { headers, tags: { name: 'create_flag' } }
    );

    const createSuccess = check(createRes, {
      'flag created': (r) => r.status === 201,
      'create time < 500ms': (r) => r.timings.duration < 500,
    });

    if (!createSuccess) {
      apiErrors.add(1);
      return;
    }
    apiErrors.add(0);
    crudDuration.add(createRes.timings.duration);

    const flag = JSON.parse(createRes.body);

    // READ flag
    const readRes = http.get(
      `${BASE_URL}/api/v1/flags/${flag.id}`,
      { headers, tags: { name: 'read_flag' } }
    );

    check(readRes, {
      'flag read': (r) => r.status === 200,
      'read time < 200ms': (r) => r.timings.duration < 200,
    });
    crudDuration.add(readRes.timings.duration);

    // UPDATE flag
    const updatePayload = JSON.stringify({
      name: `Updated ${uid}`,
      description: 'Updated by load test',
    });

    const updateRes = http.put(
      `${BASE_URL}/api/v1/flags/${flag.id}`,
      updatePayload,
      { headers, tags: { name: 'update_flag' } }
    );

    check(updateRes, {
      'flag updated': (r) => r.status === 200,
      'update time < 500ms': (r) => r.timings.duration < 500,
    });
    crudDuration.add(updateRes.timings.duration);

    // TOGGLE flag
    const togglePayload = JSON.stringify({ enabled: true });
    const toggleRes = http.post(
      `${BASE_URL}/api/v1/flags/${flag.id}/toggle/${data.stagingEnvId}`,
      togglePayload,
      { headers, tags: { name: 'toggle_flag' } }
    );

    check(toggleRes, {
      'flag toggled': (r) => r.status === 200,
      'toggle time < 300ms': (r) => r.timings.duration < 300,
    });
    crudDuration.add(toggleRes.timings.duration);

    // DELETE flag
    const deleteRes = http.del(
      `${BASE_URL}/api/v1/flags/${flag.id}`,
      null,
      { headers, tags: { name: 'delete_flag' } }
    );

    check(deleteRes, {
      'flag deleted': (r) => r.status === 204,
      'delete time < 500ms': (r) => r.timings.duration < 500,
    });
    crudDuration.add(deleteRes.timings.duration);
  });

  group('List Operations', function () {
    // List flags
    const listFlagsRes = http.get(
      `${BASE_URL}/api/v1/projects/${data.projectId}/flags`,
      { headers, tags: { name: 'list_flags' } }
    );

    check(listFlagsRes, {
      'flags listed': (r) => r.status === 200,
      'list time < 300ms': (r) => r.timings.duration < 300,
    });

    // List environments
    const listEnvsRes = http.get(
      `${BASE_URL}/api/v1/projects/${data.projectId}/environments`,
      { headers, tags: { name: 'list_environments' } }
    );

    check(listEnvsRes, {
      'environments listed': (r) => r.status === 200,
    });
  });

  sleep(0.5 + Math.random());
}

export function teardown(data) {
  if (!data.token) return;

  // Cleanup: delete test project
  const headers = {
    'Authorization': `Bearer ${data.token}`,
  };

  http.del(`${BASE_URL}/api/v1/projects/${data.projectId}`, null, { headers });
  console.log('Load test completed and cleaned up');
}
