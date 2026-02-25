import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('error_rate');
const cacheHitRate = new Rate('cache_hit_rate');
const cacheHitLatency = new Trend('cache_hit_latency', true);
const cacheMissLatency = new Trend('cache_miss_latency', true);
const latencyTrend = new Trend('request_latency', true);
const reqThroughput = new Counter('successful_requests');

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

// Fixed set of users so repeated requests go through the cache path
const USER_IDS = [1, 2, 3, 4, 5];
const LIMIT = 10;

// ──────────────────────────────────────────────
// Scenario 3 — Cache Effectiveness Test
//   Repeated requests to the same users to measure cache hit ratio
//   Phase 1: warm up the cache (low-rate)
//   Phase 2: sustained traffic to measure hit ratio
// ──────────────────────────────────────────────
export const options = {
  scenarios: {
    cache_warmup: {
      executor: 'per-vu-iterations',
      vus: 5,
      iterations: 5,        // each VU hits 5 times → 25 total warm-up requests
      maxDuration: '30s',
      exec: 'warmup',
    },
    cache_measure: {
      executor: 'constant-arrival-rate',
      rate: 50,
      timeUnit: '1s',
      duration: '1m',
      preAllocatedVUs: 25,
      maxVUs: 100,
      startTime: '35s',     // start after warm-up finishes
      exec: 'measure',
    },
  },
  thresholds: {
    http_req_duration: [
      'avg<500',
      'p(95)<800',
      'p(99)<1500',
    ],
    http_req_failed: ['rate<0.01'],
    error_rate: ['rate<0.01'],
    cache_hit_rate: ['rate>0.5'],  // at least 50 % cache hits after warm-up
  },
};

// ── warm-up phase: populate the cache ──

export function warmup() {
  for (const userId of USER_IDS) {
    const res = http.get(
      `${BASE_URL}/users/${userId}/recommendations?limit=${LIMIT}`,
      { tags: { name: 'CacheWarmup' } },
    );

    check(res, {
      'warmup status 200': (r) => r.status === 200,
    });

    sleep(0.2);
  }
}

// ── measurement phase: repeated requests, measure cache hit / miss ──

export function measure() {
  // Pick one of the fixed user IDs so we should see cache hits
  const userId = USER_IDS[Math.floor(Math.random() * USER_IDS.length)];

  const res = http.get(
    `${BASE_URL}/users/${userId}/recommendations?limit=${LIMIT}`,
    { tags: { name: 'CacheMeasure' } },
  );

  let cacheHit = false;

  const passed = check(res, {
    'status is 200':            (r) => r.status === 200,
    'has recommended_contents': (r) => {
      try {
        return JSON.parse(r.body).recommended_contents.length > 0;
      } catch (_) {
        return false;
      }
    },
  });

  if (res.status === 200) {
    try {
      const body = JSON.parse(res.body);
      cacheHit = body.meta_data?.cache_hit === true;
    } catch (_) {
      // ignore
    }
  }

  // Record cache hit/miss
  cacheHitRate.add(cacheHit);
  if (cacheHit) {
    cacheHitLatency.add(res.timings.duration);
  } else {
    cacheMissLatency.add(res.timings.duration);
  }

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

  const hitRate = data.metrics.cache_hit_rate?.values?.rate !== undefined
    ? (data.metrics.cache_hit_rate.values.rate * 100).toFixed(2) + '%'
    : 'N/A';
  const hitAvg = data.metrics.cache_hit_latency?.values?.avg?.toFixed(2) ?? 'N/A';
  const missAvg = data.metrics.cache_miss_latency?.values?.avg?.toFixed(2) ?? 'N/A';

  const summary = `
╔══════════════════════════════════════════════════╗
║  Cache Effectiveness Test — Summary              ║
╠══════════════════════════════════════════════════╣
║  Average Latency      : ${avg.padStart(10)} ms           ║
║  P95 Latency          : ${p95.padStart(10)} ms           ║
║  P99 Latency          : ${p99.padStart(10)} ms           ║
║  Throughput            : ${throughput.padStart(10)} req/s        ║
║  Error Rate            : ${errRate.padStart(10)}                ║
║  ────────────────────────────────────────────     ║
║  Cache Hit Rate        : ${hitRate.padStart(10)}                ║
║  Avg Latency (hit)     : ${hitAvg.padStart(10)} ms           ║
║  Avg Latency (miss)    : ${missAvg.padStart(10)} ms           ║
╚══════════════════════════════════════════════════╝
`;
  console.log(summary);
  return {};
}
