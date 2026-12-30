import { randomUUID } from 'node:crypto';
import { Hexagon } from 'hexagon-agent-sdk';
import { record } from './record.mjs';
import { viewer } from './viewer.mjs';

const client = await Hexagon.local();
const args = process.argv.slice(2);
if (args.length && (args.length !== 2 || args[0] !== '--view' || !/^[a-f0-9-]{36}$/i.test(args[1]))) {
  throw new Error('Usage: node order.mjs [--view RUN_ID]');
}
const run = args.length ? await client.externalRun(args[1]) : await client.track('octo-order-sample', randomUUID());
if (args.length && run.executor !== 'octo-order-sample') throw new Error('Expected an order sample run');
const server = viewer(client, run.id);
server.listen(0, '127.0.0.1', () => {
  console.log('http://127.0.0.1:' + server.address().port + '/#' + run.id);
});

if (!args.length) {
  try {
    await record(run, () => fetch('http://127.0.0.1:8080/ask', {
      method: 'POST', redirect: 'error', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ orderId: 'A-1' }), signal: AbortSignal.timeout(310000),
    }));
  } catch {
    console.error('No confirmed outcome. Inspect the existing run before starting another order.');
    process.exitCode = 1;
  }
}
