import { createInterface } from 'node:readline';
import { Readable } from 'node:stream';

// The http connector writes one data line per payload line. Only a blank line
// commits a frame. A heartbeat is a comment and EOF can cut a frame in half.
export async function record(run, request) {
  await run.claim();
  const response = await request();
  if (!response.ok || !response.headers.get('content-type')?.startsWith('text/event-stream')) {
    throw new Error('Expected the SSE response from /ask');
  }
  const stream = Readable.fromWeb(response.body);
  let name = '', data = [], index = 0;
  try {
    for await (const line of createInterface({ input: stream, crlfDelay: Infinity })) {
      if (line.startsWith('event: ')) name = line.slice(7);
      if (line.startsWith('data: ')) data.push(line.slice(6));
      if (line !== '') continue;

      if (name === 'error') {
        await run.finish('failed');
        return;
      }
      if ((name === 'agent' || name === 'answer') && data.length) {
        await run.emit('frame/' + index++, 'octo.' + name, { text: data.join('\n') });
        // The agent's done notification can precede the flow's final answer.
        if (name === 'answer') {
          await run.finish();
          return;
        }
      }
      name = '';
      data = [];
    }
    throw new Error('Stream ended before the answer');
  } finally {
    stream.destroy();
  }
}
