import assert from 'node:assert/strict';
import { once } from 'node:events';
import { test } from 'node:test';
import { record } from './record.mjs';
import { viewer } from './viewer.mjs';

function job() {
  const rows = [];
  return {
    rows,
    claim() { rows.push('claim'); },
    emit(key, kind, data) { rows.push({ key, kind, data }); },
    finish(state = 'completed') { rows.push(state); },
  };
}

function stream(text) {
  return new Response(text, { headers: { 'content-type': 'text/event-stream; charset=utf-8' } });
}

test('a heartbeat has no position and only a complete answer finishes the run', async () => {
  const run = job();
  await record(run, () => stream(': keepalive\n\nevent: agent\ndata: {"type":"done"}\n\n' +
    'event: answer\ndata: shipped\ndata: via UPS\n\n'));
  assert.deepEqual(run.rows, [
    'claim',
    { key: 'frame/0', kind: 'octo.agent', data: { text: '{"type":"done"}' } },
    { key: 'frame/1', kind: 'octo.answer', data: { text: 'shipped\nvia UPS' } },
    'completed',
  ]);
});

test('a cut stream leaves the outcome open and never starts another request', async () => {
  const run = job();
  let calls = 0;
  await assert.rejects(record(run, () => {
    calls++;
    return stream('event: agent\ndata: {"type":"done"}\n\nevent: answer\ndata: partial\n');
  }), /before the answer/);
  assert.equal(calls, 1);
  assert.equal(run.rows.at(-1).kind, 'octo.agent');
});

test('an explicit error fails the job without copying the error body', async () => {
  const run = job();
  await record(run, () => stream('event: error\ndata: private details\n\n'));
  assert.deepEqual(run.rows, ['claim', 'failed']);
});

test('reload and automatic reconnect share a cursor without sharing a request', async t => {
  const reads = [];
  const owner = { executor: 'octo-order-sample', state: 'completed' };
  const server = viewer({
    externalRun: async () => owner,
    externalEvents: async (id, after) => {
      reads.push([id, after]);
      return { events: after === '8' ? [] : [{ id: '8', type: 'run.completed', data: {} }] };
    },
  }, 'one');
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  t.after(() => server.close());
  const url = 'http://127.0.0.1:' + server.address().port + '/events?after=7';
  const last = await fetch(url);
  assert.match(await last.text(), /id: 8\ndata: .*run.completed/);
  assert.equal((await fetch(url, { headers: { 'Last-Event-ID': '8' } })).status, 204);
  assert.equal((await fetch(url, { headers: { 'Last-Event-ID': '-1' } })).status, 400);
  assert.equal((await fetch(url, { headers: { Origin: 'https://example.org' } })).status, 403);
  owner.executor = 'another-sample';
  assert.equal((await fetch(url)).status, 404);
  assert.deepEqual(reads, [['one', '7'], ['one', '8']]);
});
