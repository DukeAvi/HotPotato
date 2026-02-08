import http from 'k6/http';
import { check } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 8 },
    { duration: '2s', target: 96 },
    { duration: '45s', target: 96 },
    { duration: '10s', target: 8 },
  ],
};

export default function () {
  const res = http.get('http://127.0.0.1:8080/payload');
  check(res, { 'status 200': r => r.status === 200 });
}
