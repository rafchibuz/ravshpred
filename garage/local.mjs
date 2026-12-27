import { createServer } from 'vite';
import { existsSync, mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs';
import { applyAction, importRating, initialState, snapshot, tick } from './economy.js';

const ephemeral = process.argv.includes('--ephemeral');
const port = ephemeral ? 5187 : 5186;
const origin = 'http://127.0.0.1:' + port;
mkdirSync('tmp', { recursive: true });
const file = 'tmp/garage-local-v1.json';
let current = !ephemeral && existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : initialState();
function persist(state) {
  if (ephemeral) { current = state; return; }
  writeFileSync(file + '.next', JSON.stringify(state));
  renameSync(file + '.next', file);
  current = state;
}
if (process.argv.includes('--rating')) {
  const response = await fetch('http://127.0.0.1:8088/api/rating?channel=all&period=all', {
    signal: AbortSignal.timeout(15000), redirect: 'error',
  });
  if (!response.ok) throw new Error('Рейтинг недоступен · ' + response.status);
  const { data } = await response.json();
  importRating(current, data.items);
  current.revision++;
}

function advance() {
  const next = tick(current);
  if (current !== next) persist(next);
}

async function garage(req, res) {
  res.setHeader('Content-Type','application/json; charset=utf-8');
  res.setHeader('Cache-Control', 'no-store');
  try {
    if (req.headers.host !== '127.0.0.1:' + port || req.headers['sec-fetch-site'] === 'cross-site')
      throw new Error('Только локальный доступ');
    const query = new URL(req.url, origin).searchParams;
    let player = Number(query.get('player'));
    advance();
    if (req.method === 'GET' && query.get('since') === String(current.revision)) {
      res.writeHead(204);
      return res.end();
    }
    let result;
    if (req.method === 'POST' && req.headers.origin === origin && req.headers['content-type'] === 'application/json') {
      let body = '';
      for await (const chunk of req) {
        body += chunk;
        if (body.length > 2048) throw new Error('Слишком большой запрос');
      }
      const action = JSON.parse(body);
      player = action.player;
      advance();
      const change = applyAction(current, action);
      persist(change.state);
      result = change.result;
    } else if (req.method !== 'GET') throw new Error('Недопустимый запрос');
    res.end(JSON.stringify({ ...snapshot(current, player), result }));
  } catch (error) {
    res.statusCode = 400;
    res.end(JSON.stringify({ error: error.message }));
  }
}
const server = await createServer({
  mode: 'garage',
  server: {
    host: '127.0.0.1', port, strictPort: true, cors: false,
    fs: { deny: ['.env', '.env.*', '*.{crt,pem}', '**/.git/**', '**/tmp/**', '**/backups/**', '**/imports/**'] },
    watch: { ignored: ['**/tmp/**','**/.gocache*/**','**/backups/**','**/.pnpm-store/**'] },
  },
  plugins: [{ name:'local-garage', configureServer(s) {
    s.middlewares.use('/garage-api', garage);
  } }],
});
await server.listen();
if (process.argv.includes('--rating')) persist(current);
setInterval(() => {
  try { advance(); } catch (error) { console.error('Ошибка сохранения заезда', error); }
}, 200).unref();
console.log('Гараж · ' + origin + '/garage/');
