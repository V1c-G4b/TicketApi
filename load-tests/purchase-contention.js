import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';



const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const TOTAL_REQUESTS = Number(__ENV.TOTAL_REQUESTS || 1000);
const VUS = Number(__ENV.VUS || 100);

const EVENT_ID = __ENV.EVENT_ID || 'e0000000-0000-4000-8000-000000000001';

const accepted = new Counter('accepted_purchases');
const conflicts = new Counter('seat_conflicts');


http.setResponseCallback(http.expectedStatuses(202, 409));

export const options = {
  scenarios: {
    contention: {
      executor: 'shared-iterations',
      vus: VUS,
      iterations: TOTAL_REQUESTS,
      maxDuration: '1m',
    },
  },
  thresholds: {
    accepted_purchases: [`count==1`],
    seat_conflicts: [`count==${TOTAL_REQUESTS - 1}`],
    checks: ['rate==1.00'],
    http_req_failed: ['rate==0'],
    http_req_duration: ['p(95)<1000'],
  },
};


function uuidFrom(prefix, n) {
  return `${prefix}-0000-4000-8000-${n.toString(16).padStart(12, '0')}`;
}

export function setup() {
  const seatId = __ENV.SEAT_ID || uuidFrom('5ea70000', Date.now());
  console.log(`Assento em disputa: ${seatId}`);
  return { seatId };
}

export default function (data) {
  const userId = uuidFrom('c0000000', __VU * 1000000 + __ITER);

  const res = http.post(
    `${BASE_URL}/tickets/purchase`,
    JSON.stringify({
      eventId: EVENT_ID,
      userId: userId,
      seatId: data.seatId,
    }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'POST /tickets/purchase' },
    }
  );

  check(res, {
    'status é 202 ou 409': (r) => r.status === 202 || r.status === 409,
  });

  if (res.status === 202) {
    accepted.add(1);
    check(res, {
      '202 traz purchaseId': (r) => !!r.json('purchaseId'),
    });
  } else if (res.status === 409) {
    conflicts.add(1);
  }
}
