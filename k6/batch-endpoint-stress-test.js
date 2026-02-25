import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('error_rate');
const reqThroughput = new Counter('successful_requests');
const latencyTrend = new Trend('request_latency', true);

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// ──────────────────────────────────────────────
// Scenario 2 — Batch Endpoint Stress Test
//   Concurrent batch requests with varying page sizes
//   Ramps VUs up to stress the /recommendations/batch endpoint
// ──────────────────────────────────────────────
export const options = {
  scenarios: {
    batch_stress_small_page: {
      executor: 'ramping-vus',
      startVUs: 5,
      stages: [
        { duration: '20s', target: 20 },
        { duration: '40s', target: 50 },
        { duration: '20s', target: 0 },
      ],
      exec: 'batchSmallPage',
      tags: { page_size: 'small' },
    },
    batch_stress_medium_page: {
      executor: 'ramping-vus',
      startVUs: 5,
      stages: [
        { duration: '20s', target: 15 },
        { duration: '40s', target: 40 },
        { duration: '20s', target: 0 },
      ],
      exec: 'batchMediumPage',
      tags: { page_size: 'medium' },
    },
    batch_stress_large_page: {
      executor: 'ramping-vus',
      startVUs: 2,
      stages: [
        { duration: '20s', target: 10 },
        { duration: '40s', target: 25 },
        { duration: '20s', target: 0 },
      ],
      exec: 'batchLargePage',
      tags: { page_size: 'large' },
    },
  },
  thresholds: {
    http_req_duration: [
      'avg<1000',    // Average Latency  < 1 s
      'p(95)<2000',  // P95 Latency      < 2 s
      'p(99)<3000',  // P99 Latency      < 3 s
    ],
    http_req_failed: ['rate<0.01'],
    error_rate: ['rate<0.01'],
  },
};

// ── helpers ──

function doBatchRequest(page, limit, tagName) {
  const res = http.get(
    `${BASE_URL}/recommendations/batch?page=${page}&limit=${limit}`,
    { tags: { name: tagName } },
  );

  const isSuccess = check(res, {
    'status is 200': (r) => r.status === 200,
  });

  // These are informational checks — don't count as errors
  check(res, {
    'has results': (r) => {
      try {
        return JSON.parse(r.body).results.length > 0;
      } catch (_) {
        return false;
      }
    },
    'has summary': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.summary !== undefined && body.summary.success_count !== undefined;
      } catch (_) {
        return false;
      }
    },
  });

  // Only count HTTP-level failures as errors
  errorRate.add(!isSuccess);
  if (res.status === 200) reqThroughput.add(1);
  latencyTrend.add(res.timings.duration);

  sleep(0.2);
}

// ── scenario functions ──

// Small page size: limit 5–10
export function batchSmallPage() {
  const page  = Math.floor(Math.random() * 3) + 1;
  const limit = Math.floor(Math.random() * 6) + 5; // 5-10
  doBatchRequest(page, limit, 'BatchSmallPage');
}

// Medium page size: limit 20–50
export function batchMediumPage() {
  const page  = Math.floor(Math.random() * 3) + 1;
  const limit = Math.floor(Math.random() * 31) + 20; // 20-50
  doBatchRequest(page, limit, 'BatchMediumPage');
}

// Large page size: limit 70–100
export function batchLargePage() {
  const page  = Math.floor(Math.random() * 2) + 1;
  const limit = Math.floor(Math.random() * 31) + 70; // 70-100
  doBatchRequest(page, limit, 'BatchLargePage');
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
║  Batch Endpoint Stress Test — Summary        ║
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
