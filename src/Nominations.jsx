import React, { useEffect, useRef, useState } from 'react';
import { loadNominations, nominate } from './api.js';
import './nominations.css';

export default function Nominations({ actor, onLogin }) {
  const [results, setResults] = useState(null);
  const [mine, setMine] = useState({});
  const [busy, setBusy] = useState('');
  const [error, setError] = useState(null);
  const revision = useRef(0);

  useEffect(() => {
    let active = true;
    let loading = false;
    let initial = true;
    const refresh = async () => {
      if (loading || document.hidden) return;
      const version = revision.current;
      loading = true;
      try {
        const response = await loadNominations(initial && !!actor);
        if (!active || version !== revision.current) return;
        if (!Array.isArray(response.data)) throw new Error('Голосование пока недоступно');
        setResults(response);
        if (initial) setMine(response.mine || {});
        initial = false;
        setError((e) => e?.key ? e : null);
      } catch (e) {
        if (active && version === revision.current) setError({ message: e.message });
      } finally { loading = false; }
    };
    refresh();
    const timer = setInterval(refresh, 20000);
    document.addEventListener('visibilitychange', refresh);
    return () => { active = false; clearInterval(timer); document.removeEventListener('visibilitychange', refresh); };
  }, [actor?.id]);

  async function vote(key, login) {
    if (!actor) return onLogin();
    setBusy(key);
    setError(null);
    try {
      const updated = await nominate(key, login.trim());
      revision.current++;
      setResults(updated);
      setMine((old) => ({ ...old, ...updated.mine }));
    } catch (e) { setError({ key, message: e.message }); }
    finally { setBusy(''); }
  }

  return <>
    {error && !error.key && <p role="alert">{error.message}</p>}
    {!results && !error && <div className="clips-state">Загружаем номинации…</div>}
    {results && <>
      <p className="ballot-note">{results.open
        ? 'Один голос в каждой номинации. Можно изменить выбор или предложить другой Twitch-ник.'
        : 'Голосование закрыто. Список номинаций предварительный.'}</p>
      <section className="ballot-grid">{results.data.map(({ key, title, total, leaders }) =>
        <article className="panel ballot" key={key}>
          <div><h2>{title}</h2><small>Проголосовало · {total.toLocaleString('ru-RU')}</small></div>
          <div>{leaders?.map((n) => {
            const percent = n.votes / total * 100;
            return <button type="button" className="nominee" key={n.id}
              disabled={!results.open || !!busy} aria-pressed={mine[key] === n.login}
              onClick={() => vote(key, n.login)}>
              {n.avatar ? <img alt="" src={n.avatar} loading="lazy" /> : <b>{n.login[0]}</b>}
              <span>{n.login}<i style={{ width: percent + '%' }} /></span>
              <small>{n.votes}</small><strong>{percent.toLocaleString('ru-RU', { maximumFractionDigits: 1 })}%</strong>
            </button>;
          })}{!total && <p className="ballot-note">Пока нет голосов</p>}</div>
          {results.open && (actor ? <form onSubmit={(e) => {
            e.preventDefault();
            vote(key, new FormData(e.currentTarget).get('login'));
          }}>
            <input name="login" required maxLength={26} placeholder="Twitch-ник" aria-label={title + ' — Twitch-ник'} />
            <button disabled={!!busy} className="primary-btn">{busy === key ? 'Сохраняем…' : 'Голосовать'}</button>
          </form> : <button className="primary-btn" onClick={onLogin}>Войти через Twitch</button>)}
          {mine[key] && <small role="status">Ваш выбор — @{mine[key]}</small>}
          {error?.key === key && <small role="alert" className="red-text">{error.message}</small>}
        </article>)}</section>
    </>}
  </>;
}
