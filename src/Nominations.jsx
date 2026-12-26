import React, { useEffect, useRef, useState } from 'react';
import { loadNominations, nominate, searchChatters, nominationPage, searchStreamers, searchCars, previewNominee } from './api.js';
import { Heart, Play } from 'lucide-react';
import { normalizePlate, validPlate } from './plate.js';
import { startPreview, previewVote } from './previewBallot.js';
import NomineeManager from './NomineeManager.jsx';
import CarProposals from './CarProposals.jsx';
import './nominations.css';

export default function Nominations({ actor, onLogin }) {
  const [live, setResults] = useState(null);
  const [preview, setPreview] = useState(null);
  const results = preview || live;
  const [mine, setMine] = useState({});
  const [busy, setBusy] = useState('');
  const [error, setError] = useState(null);
  const revision = useRef(0);
  const [managing, setManaging] = useState(null);
  const [manageCars, setManageCars] = useState(false);
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let active = true;
    let loading = false;
    let initial = true;
    let lastMerge = 0;
    const refresh = async () => {
      if (loading || document.hidden) return;
      const version = revision.current;
      loading = true;
      try {
        let response = await loadNominations(initial && !!actor);
        const merges = response.data?.find(c => c.key === 'car')?.merges || 0;
        if (!initial && actor && merges !== lastMerge) response = await loadNominations(true);
        if (!active || version !== revision.current) return;
        if (!Array.isArray(response.data)) throw new Error('Голосование пока недоступно');
        setResults(response);
        if (initial || response.mine) setMine(response.mine || {});
        lastMerge = merges;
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
  }, [actor?.id, reload]);

  async function vote(key, answer) {
    if (!actor) return onLogin();
    setBusy(key);
    setError(null);
    try {
      if (preview) {
        const category = preview.data.find(c => c.key === key);
        const candidate = answer.id && category.leaders.find(n => n.id === answer.id);
        const resolved = candidate && category.kind === 'clip'
          ? await previewNominee(key, { value: candidate.url })
          : candidate || await previewNominee(key, answer);
        setPreview(previewVote(preview, key, resolved));
        return true;
      }
      const updated = await nominate(key, answer);
      revision.current++;
      setResults(updated);
      setMine((old) => ({ ...old, ...updated.mine }));
      return true;
    } catch (e) { setError({ key, message: e.message }); }
    finally { setBusy(''); }
  }

  const [group, setGroup] = useState('viewer');
  const [media, setMedia] = useState(null);
  return <>
    {error && !error.key && <p role="alert">{error.message}</p>}
    {!results && !error && <div className="clips-state">Загружаем номинации…</div>}
    {results && <>
      <div className="year-channels ballot-groups">
        <button aria-pressed={group === 'viewer'} onClick={() => setGroup('viewer')}>Зрители</button>
        <button aria-pressed={group === 'streamer'} onClick={() => setGroup('streamer')}>Стримеры и события</button>

        <small>{results.open ? 'Один голос в каждой номинации · выбор можно изменить' : 'Голосование закрыто'}</small>
      </div>
      {actor?.role === 'owner' && <div className="ballot-test">
        <button className="outline-btn" disabled={!!busy} onClick={() => {
          setError(null);
          setManageCars(false);
          setPreview(preview ? null : startPreview(live));
        }}>{preview ? 'Выйти из теста' : 'Проверить голосование'}</button>
        {preview && <span role="status">Тестовый режим · Примеры и ваши голоса видны только вам. При выходе они исчезнут.</span>}
      </div>}
      <p className="ballot-note">Лайк засчитывается как голос. Проценты считаются по зрителям, аватарки справа показывают выбор стримеров.</p>
      <section className="ballot-layout"><div className="ballot-grid">{results.data.filter(c => (c.kind === 'viewer' || c.key.startsWith('viewer-')) === (group === 'viewer')).map(c =>
        <article className={'panel ballot' + (c.key === 'clip' ? ' ballot-clip' : '')} key={(preview ? 'test:' : 'live:') + c.key}>
          <div className="ballot-title"><h2>{c.title}</h2><p>{c.hint}</p>
            {actor?.role === 'owner' && !preview &&
              <button className="merge-cars" onClick={() => setManaging(c)}>Номинанты</button>}
            {c.kind === 'car' && actor?.role === 'owner' && !preview &&
              <button className="merge-cars" onClick={() => setManageCars(true)}>Объединить дубли</button>}</div>
          <div className="ballot-caption"><span>Голосов зрителей · {c.total.toLocaleString('ru-RU')}</span><span>Стримеры</span></div>
          <Ranking key={reload + ':' + (c.merges || 0)} category={c} mine={(preview ? preview.mine : mine)[c.key]} show={item => setMedia({ ...item, kind: c.kind })} disabled={!results.open || !!busy}
            onVote={id => vote(c.key, { id })} />
          {results.open && (actor ? <BallotForm preview={!!preview} category={c} results={results} busy={!!busy} saving={busy === c.key}
            vote={value => vote(c.key, value)} /> : <button className="primary-btn" onClick={onLogin}>Войти через Twitch</button>)}
          {error?.key === c.key && <small role="alert" className="red-text">{error.message}</small>}
        </article>)}</div></section>
    </>}
    {managing && actor?.role === 'owner' && <NomineeManager category={managing} close={() => setManaging(null)}
      refresh={() => { revision.current++; setReload(n => n + 1); }} />}
    {manageCars && actor?.role === 'owner' && <CarProposals close={() => setManageCars(false)}
      refresh={() => { revision.current++; setReload(n => n + 1); }} />}
    {media && <NomineeDetails item={media} close={() => setMedia(null)} />}
  </>;
}

function NomineeDetails({ item, close }) {
  const ref = useRef(null);
  useEffect(() => { ref.current.showModal(); }, []);
  const { kind } = item;
  const [, id] = item.id.split(':');
  const src = (kind === 'clip' ? 'https://clips.twitch.tv/embed?clip=' : 'https://player.twitch.tv/?video=v')
    + encodeURIComponent(id) + '&parent=' + encodeURIComponent(location.hostname) + '&autoplay=false';
  return <dialog className="ballot-player" ref={ref} onClose={close}>
    {(kind === 'clip' || kind === 'vod') && item.url && <iframe title={item.login} src={src} allowFullScreen />}
    <div>{item.url ? <a href={item.url} target="_blank" rel="noreferrer">{item.login} ↗</a> : <p>{item.login}</p>}
      <button className="ghost-btn" onClick={() => ref.current.close()}>Закрыть</button></div>
  </dialog>;
}

function Ranking({ category, mine, disabled, show, onVote }) {
  const { key, kind, title, total, leaders, more } = category;
  const [tail, setTail] = useState([]);
  const [hasNext, setNext] = useState(more);
  const [failed, setFailed] = useState(false);
  const fetching = useRef(null);
  const list = useRef(null);
  // Refresh only the visible page below the fold. A vote must not jump the list back to the top.
  const loaded = useRef(0);
  loaded.current = tail.length;
  useEffect(() => {
    fetching.current?.abort();
    fetching.current = null;
    setFailed(false);
    const top = list.current.scrollTop;
    const rowHeight = list.current.querySelector('.nominee')?.offsetHeight;
    if (!more || !top || !loaded.current || !rowHeight) {
      setTail([]);
      setNext(more);
      return;
    }
    const offset = Math.max(0, Math.floor((top / rowHeight - 4) / 20) * 20);
    const controller = new AbortController();
    fetching.current = controller;
    nominationPage(key, 4 + offset, controller.signal).then(page => {
      if (controller.signal.aborted) return;
      setTail(old => [...old.slice(0, offset), ...page.leaders]);
      setNext(page.more);
    }).catch(() => { if (!controller.signal.aborted) setFailed(true); })
      .finally(() => { if (fetching.current === controller) fetching.current = null; });
    return () => controller.abort();
  }, [category, key, more]);
  useEffect(() => () => fetching.current?.abort(), []);
  async function next() {
    if (!hasNext || fetching.current) return;
    const controller = new AbortController();
    fetching.current = controller;
    setFailed(false);
    try {
      const page = await nominationPage(key, leaders.length + tail.length, controller.signal);
      if (controller.signal.aborted) return;
      setTail([...tail, ...page.leaders]);
      setNext(page.more);
    } catch {
      if (!controller.signal.aborted) setFailed(true);
    } finally { if (fetching.current === controller) fetching.current = null; }
  }
  const rows = [...new Map([...leaders, ...tail].map(n => [n.id, n])).values()];
  return <div className="ballot-list" tabIndex={0} aria-label={'Рейтинг · ' + title} ref={list} onScroll={e => {
    const el = e.currentTarget;
    if (el.scrollTop && el.scrollTop + el.clientHeight >= el.scrollHeight - 80 && !failed) next();
  }}>
    {rows.map((n, i) => {
      const percent = total ? n.votes / total * 100 : 0;
      const voters = n.streamers || [];
      const active = mine === n.id;
      const media = kind === 'vod' || kind === 'clip';
      const details = media || kind === 'text' || kind === 'car';
      const faces = voters.map(v => '@' + v.login).join(', ');
      const label = <><span className="nominee-name">{n.login}</span>
        {n.channel && <small>{n.channel}</small>}
        <i style={{ width: percent + '%' }} /></>;
      return <div className={'nominee' + (active ? ' selected' : '')} key={n.id}>
        <span className="place">{i + 1}</span>
        {media ? <button className="nominee-watch" aria-label={'Смотреть ' + n.login} onClick={() => show(n)}>
          {n.avatar && <img alt="" src={n.avatar} loading="lazy" />}<Play size={14} fill="white" /></button> :
          n.avatar ? <img className="nominee-photo" alt="" src={n.avatar} loading="lazy" /> :
          <b className="nominee-letter">{n.login[0]?.toUpperCase()}</b>}
        <button title={n.login} className="nominee-label" disabled={!details && disabled}
          onClick={() => details ? show(n) : onVote(n.id)}>{label}</button>
        <button type="button" className="ballot-like" disabled={disabled} aria-pressed={active}
          aria-label={'Голосовать за ' + n.login} onClick={() => onVote(n.id)}>
          <Heart size={14} fill={active ? 'currentColor' : 'none'} />{n.votes}
        </button>
        <strong>{percent.toLocaleString('ru-RU', { maximumFractionDigits: 1 })}%</strong>
        <span className="streamer-votes" title={faces} aria-label={faces || 'Нет голосов стримеров'}
          style={{ '--overlap': Math.max(0, 25 - 47 / Math.max(1, voters.length - 1)) + 'px' }}>
          {voters.map(v => v.avatar ? <img key={v.login} alt={v.login} loading="lazy" src={v.avatar} /> :
            <b key={v.login}>{v.login[0]?.toUpperCase()}</b>)}
        </span>
      </div>;
    })}
    {!rows.length && <div className="ballot-empty">Пока нет голосов</div>}
    {hasNext && <button className="more-nominees" onClick={next}>{failed ? 'Попробовать ещё раз' : 'Показать ещё ↓'}</button>}
  </div>;
}

function BallotForm({ preview, category: { kind, title, key, leaders }, results, busy, saving, vote }) {
  const [value, setValue] = useState('');
  const [extra, setExtra] = useState([]);
  const [active, setActive] = useState(false);
  const login = value.replace(/^@/, '').trim().toLowerCase();
  const validLogin = /^[a-z0-9_]{1,25}$/.test(login);
  useEffect(() => {
    if (!active || (kind !== 'streamer' && kind !== 'car')) return;
    if (kind === 'streamer' && login && !validLogin || kind === 'car' && preview) return;
    const controller = new AbortController();
    const timer = setTimeout(() => (kind === 'car' ? searchCars : searchStreamers)(login, controller.signal)
      .then(items => { if (!controller.signal.aborted) setExtra(items); }).catch(() => {}), 250);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [active, login, kind, validLogin, preview]);
  if (kind === 'viewer') return <ChatterPicker category={key} title={title} busy={busy} saving={saving} vote={id => vote({ id })} />;
  const options = kind === 'fixed' ? results.fixed : null;
  const cars = preview ? leaders.map(n => n.login) : extra;
  const suggestions = kind === 'car' ? cars.filter(name => name.toLowerCase().includes(login)) : [...new Set([...(results.streamers || []), ...extra])].filter(s => s.startsWith(login));
  const placeholder = { car: 'Модель и владелец', clip: 'Ссылка на клип Twitch', vod: 'Ссылка на запись Twitch', plate: 'Х123ХХ77 или Х123ХХ777',
    text: { project: 'Название проекта «Стаи»', 'viewer-word': 'Слово с цензурой', duo: 'Два ника', meme: 'Мем, фраза или ник', 'viewer-meme': 'Опишите событие, ставшее мемом' }[key] || 'Что случилось?',
    telegram: '@username', streamer: 'Ник стримера' }[kind];
  const valid = kind === 'streamer' ? validLogin : kind === 'plate' ? validPlate(value) : !!value.trim();
  return <form onSubmit={async e => {
    e.preventDefault();
    if (busy || !valid) return;
    setActive(false);
    if (await vote({ value: kind === 'streamer' ? login : value })) setValue('');
  }}>
    {options ? <select aria-label={title} disabled={saving} value={value} onChange={e => setValue(e.target.value)}>
      <option value="">Выберите стримера</option>
      {options.map(s => <option key={s}>{s}</option>)}
    </select> : <div className="chatter-picker" onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setActive(false); }}>
      <input placeholder={placeholder} aria-label={title + ' · ' + placeholder}
        disabled={saving} autoComplete="off" type={kind === 'clip' || kind === 'vod' ? 'url' : 'text'}
        aria-invalid={kind === 'plate' && !!value && !valid} value={value}
        maxLength={{ car: 120, plate: 14, streamer: 26, telegram: 33, text: 120 }[kind] || 1024}
        onFocus={() => setActive(true)} onChange={e => {
          setActive(true);
          setValue(kind === 'plate' ? normalizePlate(e.target.value) : e.target.value);
        }} />
      {active && (kind === 'streamer' || (kind === 'car' && suggestions.length > 0)) && <div className="chatter-options">
        {suggestions.map(name => <button key={name} type="button" onMouseDown={e => e.preventDefault()}
          onClick={() => { setValue(name); setActive(false); }}>{name}</button>)}
        {kind === 'streamer' && validLogin && !suggestions.includes(login) && <small>Новый канал проверим через Twitch</small>}
      </div>}
    </div>}
    <button className="primary-btn" disabled={busy || !valid}>{saving ? 'Сохраняем…' : kind === 'car' ? 'Предложить' : 'Голосовать'}</button>
  </form>;
}

function ChatterPicker({ category, title, vote, busy, saving }) {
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
        const list = await searchChatters(query, category, controller.signal);
        if (controller.signal.aborted) return;
        setItems(list);
        setIndex(0);
        setMessage(list.length ? '' : 'В рейтинге за 2026 год ник не найден');
      } catch {
        if (!controller.signal.aborted) setMessage('Не удалось загрузить список');
      }
    }, 280);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [expanded, query, category]);

  const select = (n) => { setChosen(n); setText(n.login); setActive(false); };
  return <form onSubmit={(e) => { e.preventDefault(); if (chosen && !busy) { vote(chosen.id).then(ok => { if (ok) { setChosen(null); setText(''); } }); } }}>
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
