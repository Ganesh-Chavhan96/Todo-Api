import http from 'k6/http';
import { check, sleep } from 'k6';

// Ramp up to 20 virtual users, hold, then ramp down.
export const options = {
  stages: [
    { duration: '10s', target: 20 },
    { duration: '30s', target: 20 },
    { duration: '10s', target: 0 },
  ],
  // The test fails if either of these is not met.
  thresholds: {
    http_req_failed: ['rate<0.01'],   // less than 1% failed requests
    http_req_duration: ['p(95)<200'], // 95% of requests faster than 200 ms
  },
};

const BASE_URL = 'http://localhost:8080/v1/todos';
const JSON_HEADERS = { headers: { 'Content-Type': 'application/json' } };

// Each virtual user runs this function again and again.
export default function () {
  const created = http.post(BASE_URL, JSON.stringify({ name: 'load test todo' }), JSON_HEADERS);
  check(created, { 'create returns 201': (r) => r.status === 201 });
  const id = created.json('id');

  const fetched = http.get(`${BASE_URL}/${id}`);
  check(fetched, { 'get returns 200': (r) => r.status === 200 });

  const updated = http.patch(`${BASE_URL}/${id}`, JSON.stringify({ status: 'completed' }), JSON_HEADERS);
  check(updated, { 'update returns 200': (r) => r.status === 200 });

  const list = http.get(BASE_URL);
  check(list, { 'list returns 200': (r) => r.status === 200 });

  // Clean up, so the list does not grow during the test.
  const deleted = http.del(`${BASE_URL}/${id}`);
  check(deleted, { 'delete returns 204': (r) => r.status === 204 });

  sleep(1);
}
