import React, { useEffect, useRef, useState } from 'react';
import { carProposals, mergeCars } from './api.js';

export default function CarProposals({ close, refresh }) {
  const dialog = useRef(null);
  const [query, setQuery] = useState('');
  const [offset, setOffset] = useState(0);
  const [page, setPage] = useState(null);
  const [keep, setKeep] = useState(null);
  const [from, setFrom] = useState(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [version, setVersion] = useState(0);

  useEffect(() => { dialog.current.showModal(); }, []);
  useEffect(() => {
    const controller = new AbortController();
    setPage(null);
    setError('');
    const timer = setTimeout(async () => {
      try {
        const response = await carProposals(query, offset, controller.signal);
        if (!controller.signal.aborted) setPage(response);
      } catch (e) {
        if (!controller.signal.aborted) setError(e.message);
      }
    }, query ? 250 : 0);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [query, offset, version]);

  function choose(row) {
    setMessage('');
    if (!keep) setKeep(row);
    else if (row.id === keep.id) { setKeep(null); setFrom(null); }
    else setFrom(row.id === from?.id ? null : row);
  }

  async function merge() {
    if (!keep || !from || busy) return;
    setBusy(true);
    setError('');
    try {
      await mergeCars(from.id, keep.id);
      setMessage('Голоса объединены. Осталась «' + keep.name + '».');
      setFrom(null);
      setKeep(null);
      setOffset(0);
      setQuery('');
      setVersion(v => v + 1);
      refresh();
    } catch (e) { setError(e.message); }
    finally { setBusy(false); }
  }

  return <dialog className="car-proposals" aria-labelledby="cars-title" ref={dialog} onClose={close}
    onCancel={e => { if (busy) e.preventDefault(); }}>
    <header><h2 id="cars-title">Объединение дублей</h2>
      <button className="ghost-btn" disabled={busy} onClick={close}>Закрыть</button></header>
    <p>Сначала выберите название, которое останется, затем его дубль.</p>
    <input type="search" aria-label="Поиск по машине или автору" placeholder="Машина или ник автора"
      value={query} maxLength={120} disabled={busy} onChange={e => { setOffset(0); setQuery(e.target.value); }} />
    <div key={offset + ':' + query} className="car-proposal-list">
      {!page && !error && <p>Загрузка…</p>}
      {page?.data?.length === 0 && <p>Предложений не найдено</p>}
      {page?.data?.map(row => <button key={row.id} disabled={busy} onClick={() => choose(row)}
        aria-pressed={keep?.id === row.id || from?.id === row.id}>
        <span><b>{row.name}</b><small>{row.author ? '@' + row.author : 'Автор неизвестен'} · Зрители {row.votes} · Стримеры {row.streamers}</small></span>
        <strong>{keep?.id === row.id ? 'Оставить' : from?.id === row.id ? 'Дубль' : 'Выбрать'}</strong>
      </button>)}
    </div>
    {(offset > 0 || page?.more) && <footer>
      <button className="ghost-btn" disabled={busy || !offset} onClick={() => setOffset(offset - 30)}>Назад</button>
      <button className="ghost-btn" disabled={busy || !page?.more} onClick={() => setOffset(offset + 30)}>Далее</button>
    </footer>}
    {keep && <section>
      <p>Оставить «<b>{keep.name}</b>»</p>
      {from && <p>Перенести сюда все голоса за «<b>{from.name}</b>». Повторные предложения дубля тоже попадут сюда. Отменить объединение нельзя.</p>}
      <footer>
        <button className="ghost-btn" disabled={busy} onClick={() => choose(keep)}>Сбросить</button>
        {from && <button className="primary-btn" disabled={busy} onClick={merge}>{busy ? 'Объединяем…' : 'Объединить голоса'}</button>}
      </footer>
    </section>}
    {error && <p role="alert">{error}</p>}
    {message && <p role="status">{message}</p>}
  </dialog>;
}
