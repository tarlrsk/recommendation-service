import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('error_rate');
const reqThroughput = new Counter('successful_requests');
const latencyTrend = new Trend('request_latency', true);

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// ──────────────────────────────────────────────
// Scenario 1 — Single User Load Test
//   100 requests/second for 1 minute
// ──────────────────────────────────────────────
export const options = {
  scenarios: {
    single_user_load: {
      executor: 'constant-arrival-rate',
      rate: 100,              // 100 iterations per timeUnit
      timeUnit: '1s',         // → 100 req/s
      duration: '1m',
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_duration: [
      'avg<500',   // Average Latency  < 500 ms
      'p(95)<800', // P95 Latency      < 800 ms
      'p(99)<1500', // P99 Latency     < 1500 ms
    ],
    http_req_failed: ['rate<0.01'],   // Error Rate < 1 %
    error_rate: ['rate<0.01'],
  },
};

export default function () {
  const userId = Math.floor(Math.random() * 20) + 1;
  const limit  = Math.floor(Math.random() * 10) + 1; // 1-10

  const res = http.get(
    `${BASE_URL}/users/${userId}/recommendations?limit=${limit}`,
    { tags: { name: 'GetRecommendationsByUserId' } },
  );

  const passed = check(res, {
    'status is 200':            (r) => r.status === 200,
    'has recommended_contents': (r) => {
      try {
        return JSON.parse(r.body).recommended_contents.length > 0;
      } catch (_) {
        return false;
      }
    },
    'has meta_data':            (r) => {
      try {
        return JSON.parse(r.body).meta_data !== undefined;
      } catch (_) {
        return false;
      }
    },
  });

  errorRate.add(!passed);
  if (res.status === 200) reqThroughput.add(1);
  latencyTrend.add(res.timings.duration);

  sleep(0.1);
}

export function handleSummary(data) {
  const avg = data.metrics.http_req_duration?.values?.avg?.toFixed(2) ?? 'N/A';
  const p95 = data.metrics.http_req_duration?.values?.['p(95)']?.toFixed(2) ?? 'N/A';
  const p99 = data.metrics.http_req_duration?.values?.['p(99)']?.toFixed(2) ?? 'N/A';
  const throughput = data.metrics.http_reqs?.values?.rate?.toFixed(2) ?? 'N/A';
  const errRate = data.metrics.http_req_failed?.values?.rate !== undefined
    ? (data.metrics.http_req_failed.values.rate * 100).toFixed(2) + '%'
    : 'N/A';

  const summary = `
╔══════════════════════════════════════════════╗
║   Single User Load Test — Summary            ║
╠══════════════════════════════════════════════╣
║  Average Latency : ${avg.padStart(10)} ms              ║
║  P95 Latency     : ${p95.padStart(10)} ms              ║
║  P99 Latency     : ${p99.padStart(10)} ms              ║
║  Throughput       : ${throughput.padStart(10)} req/s           ║
║  Error Rate       : ${errRate.padStart(10)}                   ║
╚══════════════════════════════════════════════╝
`;
  console.log(summary);
  return {};
}
