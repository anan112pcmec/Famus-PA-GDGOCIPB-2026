import { runFlow } from '../lib/flow.ts';

export const options = { thresholds: { checks: ['rate==1'] } };

export default function () { runFlow('user-preferred-relation-types'); }
