import test from 'node:test';
import assert from 'node:assert/strict';
import { uploadFile } from '../src/api.js';

test('file uploads use sequential same-origin chunks without site credentials', async (t) => {
  globalThis.document = { cookie: '' };
  t.after(() => { delete globalThis.document; });
  const calls = [];
  let url = '/video-storage/upload';
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    if (path === '/api/uploads/ticket') return Response.json({ url, token: 'grant' });
    assert.equal(options.credentials, 'omit');
    assert.equal(options.redirect, 'error');
    assert.equal(options.mode, 'same-origin');
    assert.equal(options.headers.Authorization, 'Bearer grant');
    calls.push([path, options.body?.size]);
    if (path.endsWith('/status')) return Response.json({ receipt: 'done' });
    return new Response(null, { status: path.endsWith('last=1') ? 202 : 204 });
  });
  const progress = [];
  const file = new Blob([new Uint8Array(8 * 1024 * 1024 + 1)]);
  assert.equal(await uploadFile(file, p => progress.push(p)), 'done');
  assert.deepEqual(progress, [99, 100]);
  assert.deepEqual(calls, [
    [url + '?part=0&last=0', 8388608], [url + '?part=1&last=1', 1], [url + '/status', undefined],
  ]);
  url = 'https://storage.invalid/upload';
  await assert.rejects(uploadFile(file, () => {}), /не подключён/);
  await assert.rejects(uploadFile({ size: 209715201 }, () => {}), /200/);
  assert.equal(calls.length, 3);
});
