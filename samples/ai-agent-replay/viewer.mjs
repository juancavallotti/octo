import { createServer } from 'node:http';
import { readFileSync } from 'node:fs';

const html = readFileSync(new URL('viewer.html', import.meta.url));
const terminal = new Set(['completed', 'failed', 'cancelled']);

// One local viewer serves exactly one run. No client can start a new order.
export function viewer(client, runId) {
  return createServer(async (req, res) => {
    res.setHeader('Cache-Control', 'no-store');
    const host = '127.0.0.1:' + req.socket.localPort;
    if (req.method !== 'GET' || req.headers.host !== host ||
        (req.headers.origin && req.headers.origin !== 'http://' + host)) {
      return res.writeHead(403).end();
    }
    const url = new URL(req.url, 'http://' + host);
    if (url.pathname === '/') return res.writeHead(200, { 'Content-Type': 'text/html' }).end(html);
    if (url.pathname !== '/events') return res.writeHead(404).end();

    // Automatic reconnect sends the header. Reloading the page needs the saved cursor.
    const after = req.headers['last-event-id'] ?? url.searchParams.get('after') ?? '0';
    if (!/^(0|[1-9][0-9]{0,18})$/.test(after)) return res.writeHead(400).end();
    try {
      const run = await client.externalRun(runId);
      if (run.executor !== 'octo-order-sample') return res.writeHead(404).end();
      const { events } = await client.externalEvents(runId, after);
      if (!events.length && terminal.has(run.state)) return res.writeHead(204).end();

      // Bound the reader connection to one page. EventSource requests the next one.
      res.writeHead(200, { 'Content-Type': 'text/event-stream' });
      res.write('retry: 750\n\n');
      for (const { id, type, data } of events) {
        const text = type === 'octo.agent' || type === 'octo.answer' ? data.text : '';
        res.write('id: ' + id + '\ndata: ' + JSON.stringify({ type, text }) + '\n\n');
      }
      res.end();
    } catch {
      res.writeHead(503).end();
    }
  });
}
