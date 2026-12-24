import React, { useEffect, useRef, useState } from 'react';
import { loadNominations, nominate, searchChatters } from './api.js';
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

  async function vote(key, id) {
    if (!actor) return onLogin();
    setBusy(key);
    setError(null);
    try {
      const updated = await nominate(key, id);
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
        ? 'Один голос в каждой номинации. Выберите участника из топа или найдите зрителя по нику. Выбор Равшана учитывается отдельно.'
        : 'Голосование закрыто.'}</p>
      <section className="ballot-grid">{results.data.map(({ key, title, total, leaders, choice, hint }) =>
        <article className="panel ballot" key={key}>
          <div><h2>{title}</h2>{hint && <p className="ballot-note">{hint}</p>}<small>Проголосовало · {total.toLocaleString('ru-RU')}</small></div>
          {choice && <div className="streamer-choice">
            {choice.avatar && <img alt="" src={choice.avatar} />}<span>Выбор Равшана</span><strong>@{choice.login}</strong>
          </div>}
          <div>{leaders?.map((n) => {
            const percent = n.votes / total * 100;
            return <button type="button" className="nominee" key={n.id}
              disabled={!results.open || !!busy} aria-pressed={mine[key] === n.login}
              onClick={() => vote(key, n.id)}>
              {n.avatar ? <img alt="" src={n.avatar} loading="lazy" /> : <b>{n.login[0]}</b>}
              <span>{n.login}<i style={{ width: percent + '%' }} /></span>
              <small>{n.votes}</small><strong>{percent.toLocaleString('ru-RU', { maximumFractionDigits: 1 })}%</strong>
            </button>;
          })}{!total && <p className="ballot-note">Пока нет голосов</p>}</div>
          {results.open && (actor ? <ChatterPicker title={title} busy={!!busy} saving={busy === key} vote={(id) => vote(key, id)} /> : <button className="primary-btn" onClick={onLogin}>Войти через Twitch</button>)}
          {mine[key] && <small role="status">Ваш выбор — @{mine[key]}</small>}
          {error?.key === key && <small role="alert" className="red-text">{error.message}</small>}
        </article>)}</section>
    </>}
  </>;
}

function ChatterPicker({ title, vote, busy, saving }) {
  const uid = React.useId();
  const [text, setText] = useState('');
  const [chosen, setChosen] = useState(null);
  const [active, setActive] = useState(false);
  const [index, setIndex] = useState(0);
  const [items, setItems] = useState([]);
  const [message, setMessage] = useState('');
  const query = text.trim().replace(/^@/, '').toLowerCase();
  const expanded = active && !chosen && !!query;
  useEffect(() => {
    if (!expanded) return;
    if (!/^[a-z0-9_]{1,25}$/.test(query)) {
      setMessage('Введите Twitch-ник латиницей');
      return;
    }
    const controller = new AbortController();
    setMessage('Ищем в чате…');
    const timer = setTimeout(async () => {
      try {
        const list = await searchChatters(query, controller.signal);
        if (controller.signal.aborted) return;
        setItems(list);
        setIndex(0);
        setMessage(list.length ? '' : 'В рейтинге за 2026 год ник не найден');
      } catch {
        if (!controller.signal.aborted) setMessage('Не удалось загрузить список');
      }
    }, 280);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [expanded, query]);

  const select = (n) => { setChosen(n); setText(n.login); setActive(false); };
  return <form onSubmit={(e) => { e.preventDefault(); if (chosen && !busy) vote(chosen.id); }}>
    <div className="chatter-picker" onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) setActive(false); }}>
      <input role="combobox" aria-expanded={expanded} aria-controls={expanded ? uid : undefined}
        aria-activedescendant={expanded && items[index] ? uid + index : undefined}
        aria-autocomplete="list" aria-label={title + ' — Twitch-ник'} autoComplete="off"
        maxLength={26} placeholder="Найти чаттера" value={text} disabled={saving}
        onFocus={() => setActive(true)}
        onChange={(e) => {
          const value = e.target.value;
          if (query !== value.trim().replace(/^@/, '').toLowerCase()) setItems([]);
          setChosen(null);
          setActive(true);
          setText(value);
        }}
        onKeyDown={(e) => {
          if (e.key === 'Escape') setActive(false);
          if (!expanded || !items.length) return;
          if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault();
            const next = (index + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
            setIndex(next);
            document.getElementById(uid + next)?.scrollIntoView({ block: 'nearest' });
          }
          if (e.key === 'Enter') { e.preventDefault(); select(items[index]); }
        }} />
      {expanded && <div id={uid} role="listbox" aria-label="Зрители" className="chatter-options">
        {message && <small role="status">{message}</small>}
        {items.map((n, i) => <button key={n.id} id={uid + i} type="button" role="option" tabIndex={-1}
          aria-selected={i === index} onMouseDown={(e) => e.preventDefault()} onClick={() => select(n)}>
          {n.avatar ? <img alt="" src={n.avatar} /> : <b>{n.login[0].toUpperCase()}</b>}{n.login}
        </button>)}
      </div>}
    </div>
    <button disabled={busy || !chosen} className="primary-btn">{saving ? 'Сохраняем…' : 'Голосовать'}</button>
  </form>;
}
