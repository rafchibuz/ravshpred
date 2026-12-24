import test from 'node:test';
import assert from 'node:assert/strict';
import worker from '../deploy/media-edge/worker.js';

const keys = await crypto.subtle.generateKey('Ed25519', true, ['sign','verify']);
const publicKey = Buffer.from(await crypto.subtle.exportKey('raw', keys.publicKey)).toString('base64url');

async function grant(Action, ttl = 120) {
  const body = Buffer.from(JSON.stringify({ Action, ID: 'b'.repeat(32), Expires: Math.floor(Date.now()/1000) + ttl })).toString('base64url');
  const signature = await crypto.subtle.sign('Ed25519', keys.privateKey, Buffer.from(body));
  return body + '.' + Buffer.from(signature).toString('base64url');
}
function run(path, fetch, options = {}, success = true) {
  const headers = { 'CF-Connecting-IP': '192.0.2.1', cookie: 'session=private', ...options.headers };
  return worker.fetch(new Request('https://ravshan.tv/video-storage/' + path, { ...options, headers }), {
    MEDIA_PUBLIC_KEY: publicKey, MEDIA: { fetch }, REQUESTS: { limit: async () => ({ success }) },
  });
}

test('invalid requests never enter the storage tunnel', async () => {
  let calls = 0;
  const fetch = () => { calls++; };
  for (const [path, status] of [['health',404],['watch',403],['watch?token=bogus',403],
    ['watch?token=' + await grant('watch', -1),403],['watch?token=' + await grant('upload'),403],
    ['upload/status',403],['upload',404]]) {
    assert.equal((await run(path, fetch)).status, status);
  }
  assert.equal((await run('watch', fetch, {}, false)).status, 429);
  assert.equal(calls, 0);
});

test('range requests are streamed without cookies, host details or redirects', async () => {
  const token = await grant('watch');
  const path = 'watch?token=' + token;
  const headers = { location:'http://internal.invalid', 'x-host':'internal', 'set-cookie':'bad',
    'content-type':'video/mp4', 'content-range':'bytes 0-1/4', 'cache-control':'private, max-age=60' };
  const res = await run(path, (url, opts) => {
    assert.equal(url, 'http://media:8090/' + path);
    assert.deepEqual([...opts.headers], [['range','bytes=0-1']]);
    assert.equal(opts.redirect, 'manual');
    return new Response('ok', { status: 206, headers });
  }, { headers: { range:'bytes=0-1' } });
  assert.equal(res.status,206);
  assert.equal(res.headers.get('content-range'),'bytes 0-1/4');
  assert.equal(await res.text(),'ok');
  for (const key of ['location','x-host','set-cookie']) assert.equal(res.headers.get(key),null);
  for (const status of [302, 500, 404]) {
    const err = await run(path, () => new Response('internal', { status, headers }));
    assert.equal(err.status, status === 404 ? 404 : 502);
    assert.equal(err.headers.get('location'),null);
    assert.equal(await err.text(),'');
  }
  const offline = await run(path, () => { throw Error('internal'); });
  assert.equal(offline.status,503);
  assert.equal(await offline.text(),'');
});

test('only signed upload requests reach the fixed target and only receipts return', async () => {
  const headers = { authorization: 'Bearer ' + await grant('upload') };
  const receipt = await grant('receipt');
  const result = await run('upload?part=0&last=1', async (url, opts) => {
    assert.equal(url,'http://media:8090/upload?part=0&last=1');
    assert.equal(opts.headers.get('cookie'),null);
    assert.equal(await new Response(opts.body).text(),'file');
    return new Response(null, { status: 202 });
  }, { method: 'PUT', headers, body:'file' });
  assert.equal(result.status,202);
  const poll = await run('upload/status', () => Response.json({ receipt, server:'internal' }), { headers });
  assert.deepEqual(await poll.json(), { receipt });
});
