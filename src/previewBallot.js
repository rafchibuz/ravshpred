// An isolated copy for the owner's current tab. Never send preview votes to the live ballot.
export function startPreview(results) {
  return { ...results, open: true, mine: {}, data: results.data.map(c => {
    const samples = c.kind === 'car' ? ['Тестовая машина А', 'Тестовая машина Б']
      : c.kind === 'viewer' ? ['demo_alex', 'demo_fox'] : [];
    const leaders = samples.map((login, i) => ({ id: 'demo:' + i, login, votes: 2 - i }));
    return { ...c, more: false, leaders, total: leaders.length ? 3 : 0 };
  }) };
}

export function previewVote(state, key, candidate) {
  const section = state.data.find(c => c.key === key);
  const old = state.mine[key];
  const chosen = section.leaders.find(n => n.id === candidate.id ||
    (section.kind === 'car' && n.login.toLowerCase() === candidate.login?.toLowerCase())) || candidate;
  if (!chosen.login || !chosen.id) throw new Error('Вариант недоступен');
  if (old === chosen.id) return state;
  const options = section.leaders.slice();
  if (!options.includes(chosen)) options.push({ ...chosen, votes: 0 });
  const leaders = options.map(n => ({ ...n, votes: n.votes + Number(n.id === chosen.id) - Number(n.id === old) }))
    .filter(n => n.votes > 0).sort((a, b) => b.votes - a.votes);
  return { ...state, mine: { ...state.mine, [key]: chosen.id },
    data: state.data.map(c => c.key === key ? { ...c, leaders, total: c.total + Number(!old) } : c) };
}
