// Override: k6 run -e BASE_URL=http://host:port src/tests/users.test.ts
export const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/$/, '') + '/api/v1';
