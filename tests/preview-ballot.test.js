import test from 'node:test';
import assert from 'node:assert/strict';
import { startPreview, previewVote } from '../src/previewBallot.js';

test('preview votes move between suggestions without changing the public ballot', () => {
  const real = { open: false, data: [{ key: 'car', kind: 'car', total: 45, more: true, leaders: [] }] };
  const initial = startPreview(real);
  const next = previewVote(initial, 'car', { id: 'car:1', login: 'New' });
  assert.equal(next.data[0].total, 4);
  assert.equal(previewVote(next, 'car', { id: 'car:1' }), next);
  const changed = previewVote(next, 'car', { id: 'demo:1' });
  assert.deepEqual(changed.data[0].leaders.map(n => n.votes), [2,2]);
  assert.equal(changed.data[0].total, 4);
  assert.equal(real.data[0].total, 45);
  assert.equal(real.open, false);
  assert.deepEqual(real.data[0].leaders, []);
  assert.deepEqual(startPreview(real), initial);
});
