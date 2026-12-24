// Only the public verification key is installed here. There is no Internet origin fallback.
const site = 'https://ravshan.tv';
const deny = status => new Response(null, { status, headers: { 'cache-control': 'no-store' } });
function decode(value) {
  return Uint8Array.from(atob(value.replaceAll('-', '+').replaceAll('_', '/')), c => c.charCodeAt(0));
}

async function valid(token, action, publicKey) {
  if (!token || token.length > 2048 || !/^[\w-]+\.[\w-]{86}$/.test(token)) return false;
  const [body, signature] = token.split('.');
  const key = await crypto.subtle.importKey('raw', decode(publicKey), 'Ed25519', false, ['verify']);
  if (!await crypto.subtle.verify('Ed25519', key, decode(signature), new TextEncoder().encode(body))) return false;
  const grant = JSON.parse(new TextDecoder().decode(decode(body)));
  return grant.Action === action && grant.Expires > Date.now() / 1000 && /^[a-f0-9]{32}$/.test(grant.ID);
}

export default {
  async fetch(request, env) {
    try {
      const url = new URL(request.url);
      const { method } = request;
      const watch = url.pathname === '/video-storage/watch' && ['GET', 'HEAD'].includes(method);
      const put = url.pathname === '/video-storage/upload' && method === 'PUT';
      const poll = url.pathname === '/video-storage/upload/status' && method === 'GET';
      if (url.origin !== site || !(watch || put || poll)) return deny(404);
      const origin = request.headers.get('origin');
      if (origin && origin !== site) return deny(403);
      const client = request.headers.get('CF-Connecting-IP');
      if (!client || !(await env.REQUESTS.limit({ key: client })).success) return deny(429);
      const token = watch ? url.searchParams.get('token') : request.headers.get('authorization')?.match(/^Bearer (.+)$/)?.[1];
      if (!await valid(token, watch ? 'watch' : 'upload', env.MEDIA_PUBLIC_KEY)) return deny(403);

      const headers = new Headers();
      let path = '/upload/status';
      if (watch) {
        path = '/watch?token=' + token;
        const range = request.headers.get('range');
        if (range) {
          if (!/^bytes=(?:\d{1,12}-\d{0,12}|-\d{1,12})$/.test(range)) return deny(416);
          headers.set('range', range);
        }
      } else {
        headers.set('authorization', 'Bearer ' + token);
        if (put) {
          if (!/^\?part=([0-9]|1\d|2[0-4])&last=[01]$/.test(url.search)) return deny(400);
          if (!request.body || Number(request.headers.get('content-length')) > 8388608) return deny(413);
          path = '/upload' + url.search;
          headers.set('content-type', 'application/octet-stream');
        }
      }
      const result = await env.MEDIA.fetch('http://media:8090' + path, {
        method, headers, body: put ? request.body : null, redirect: 'manual',
      });
      // Drop origin errors and redirects, including their bodies and diagnostic headers.
      if (!result.ok) {
        await result.body?.cancel();
        return deny([400,403,404,409,410,413,416,422,503,507].includes(result.status) ? result.status : 502);
      }
      if (put || (poll && result.status === 202)) {
        if (![202, 204].includes(result.status)) return deny(502);
        return new Response(null, { status: result.status, headers: { 'cache-control': 'no-store' } });
      }
      if (poll) {
        const { receipt } = await result.json();
        if (!await valid(receipt, 'receipt', env.MEDIA_PUBLIC_KEY)) return deny(502);
        return Response.json({ receipt }, { headers: { 'cache-control': 'no-store' } });
      }
      if (![200,206].includes(result.status) || result.headers.get('content-type') !== 'video/mp4') return deny(502);
      const safe = new Headers({
        'content-type': 'video/mp4', 'x-content-type-options': 'nosniff',
        'cross-origin-resource-policy': 'same-origin', 'referrer-policy': 'no-referrer',
        'cache-control': result.headers.get('cache-control') || 'no-store',
      });
      for (const name of ['accept-ranges', 'content-length', 'content-range', 'last-modified']) {
        if (result.headers.has(name)) safe.set(name, result.headers.get(name));
      }
      return new Response(method === 'HEAD' ? null : result.body, { status: result.status, headers: safe });
    } catch {
      return deny(503);
    }
  },
};
