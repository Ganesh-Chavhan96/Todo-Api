import http from 'k6/http';
import { check, sleep } from 'k6';

// Options (all optional):
//   BASE_URL    which server to test
//   SEED_COUNT  how many todos should exist before the test starts (default 1000)
//   CLEANUP     set to true to delete the seed todos after the test
// Example:
//   k6 run -e SEED_COUNT=5000 -e CLEANUP=true loadtest/todo.js
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080/v1/todos';
const SEED_COUNT = Number(__ENV.SEED_COUNT || 1000);
const CLEANUP = __ENV.CLEANUP === 'true';

const JSON_HEADERS = { 'Content-Type': 'application/json' };
const STATUSES = ['pending', 'in_progress', 'completed'];

export const options = {
  setupTimeout: '5m',
  teardownTimeout: '5m',
  stages: [
    { duration: '10s', target: 20 },
    { duration: '30s', target: 50 },
    { duration: '10s', target: 0 },
  ],
  // The test fails if any of these is not met. {endpoint:...} picks the
  // requests we tagged with that name below.
  thresholds: {
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
    'http_req_duration{endpoint:create}': ['p(95)<200'],
    'http_req_duration{endpoint:get}': ['p(95)<200'],
    'http_req_duration{endpoint:update}': ['p(95)<200'],
    'http_req_duration{endpoint:list}': ['p(95)<500'],
    'http_req_duration{endpoint:list_filtered}': ['p(95)<500'],
    'http_req_duration{endpoint:delete}': ['p(95)<200'],
  },
};

// The name tag groups /todos/1, /todos/2, ... into one line in the results.
function tags(endpoint) {
  return { tags: { endpoint: endpoint, name: endpoint } };
}

function body(value) {
  return JSON.stringify(value);
}

// Runs once before the test: makes sure the database has SEED_COUNT todos,
// so the list endpoints are tested with realistic data and not an empty table.
// Todos that already exist count, so running the test again does not add more.
export function setup() {
  const existing = http.get(BASE_URL, { tags: { name: 'setup' } }).json().length;
  const missing = Math.max(0, SEED_COUNT - existing);
  console.log(`${existing} todos exist, creating ${missing} more...`);

  const ids = [];
  for (let i = 0; i < missing; i++) {
    const res = http.post(
      BASE_URL,
      body({ name: `seed todo ${existing + i}`, status: STATUSES[i % STATUSES.length] }),
      { headers: JSON_HEADERS, tags: { name: 'setup' } },
    );
    if (res.status !== 201) {
      throw new Error(`setup failed: ${res.status} ${res.body}`);
    }
    ids.push(res.json('id'));
  }
  return { ids: ids };
}

// Runs once after the test. By default the seed todos stay in the database.
// With CLEANUP=true, the ones created in this run are deleted.
export function teardown(data) {
  if (!CLEANUP) {
    return;
  }
  for (const id of data.ids) {
    http.del(`${BASE_URL}/${id}`, null, { tags: { name: 'teardown' } });
  }
}

// Each virtual user runs this again and again.
export default function () {
  const created = http.post(
    BASE_URL,
    body({ name: `load test ${__VU}-${__ITER}` }),
    { headers: JSON_HEADERS, ...tags('create') },
  );
  check(created, { 'create returns 201': (r) => r.status === 201 });
  const id = created.json('id');

  const fetched = http.get(`${BASE_URL}/${id}`, tags('get'));
  check(fetched, { 'get returns 200': (r) => r.status === 200 });

  const updated = http.patch(
    `${BASE_URL}/${id}`,
    body({ status: 'completed' }),
    { headers: JSON_HEADERS, ...tags('update') },
  );
  check(updated, { 'update returns 200': (r) => r.status === 200 });

  const list = http.get(BASE_URL, tags('list'));
  check(list, { 'list returns 200': (r) => r.status === 200 });

  const filtered = http.get(`${BASE_URL}?status=completed&search=load`, tags('list_filtered'));
  check(filtered, { 'filtered list returns 200': (r) => r.status === 200 });

  // Clean up, so the data does not keep growing during the test.
  const deleted = http.del(`${BASE_URL}/${id}`, null, tags('delete'));
  check(deleted, { 'delete returns 204': (r) => r.status === 204 });

  sleep(1);
}
