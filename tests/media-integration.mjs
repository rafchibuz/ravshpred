// Run by Go's TestWorkerAndUploader with synthetic credentials and a local media host.
import edge from '../deploy/media-edge/worker.js';
import fs from 'node:fs';
import { uploadFile } from '../src/api.js';
import assert from 'node:assert/strict';

const [base, key, token, watch, check, file] = process.argv.slice(2);
const localFetch = globalThis.fetch;
globalThis.document = { cookie: '' };
const env = {
  MEDIA_PUBLIC_KEY: key,
  REQUESTS: { limit: async () => ({ success: true }) },
  MEDIA: { fetch: (url, init) => {
    assert.equal(new URL(url).origin, 'http://media:8090');
    return localFetch(url.replace('http://media:8090', base), { ...init, duplex: 'half' });
  } },
};
globalThis.fetch = async (path, options = {}) => {
  if (path === '/api/uploads/ticket') return Response.json({ url: '/video-storage/upload', token });
  const request = new Request('https://ravshan.tv' + path, {
    ...options, headers: { 'CF-Connecting-IP': '192.0.2.1', ...options.headers },
  });
  return edge.fetch(request, env);
};
const ready = await fetch('/video-storage/check', { headers: { Authorization: 'Bearer ' + check } });
assert.equal(ready.status, 204);
assert.ok(ready.headers.get('x-media-ready'));
const receipt = await uploadFile(new Blob([fs.readFileSync(file)]), () => {});
assert.ok(receipt.length > 100);
const response = await fetch('/video-storage/watch?token=' + watch, { headers: { Range: 'bytes=0-9' } });
assert.equal(response.status, 206);
assert.equal((await response.arrayBuffer()).byteLength, 10);
assert.match(response.headers.get('cache-control'), /^private, max-age=\d+$/);
assert.equal(JSON.stringify([...response.headers]).includes(base), false);
