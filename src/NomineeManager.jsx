import React, { useEffect, useRef, useState } from 'react';
import { managedNominees, moderateNominee } from './api.js';

export default function NomineeManager({ category, close, refresh }) {
  const dialog = useRef(null);
  const [query, setQuery] = useState('');
  const [offset, setOffset] = useState(0);
  const [page, setPage] = useState(null);
  const [item, setItem] = useState(null);
  const [label, setLabel] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [version, setVersion] = useState(0);

  useEffect(() => { dialog.current.showModal(); }, []);
  useEffect(() => {
    const controller = new AbortController();
    setPage(null);
    setError('');
    const timer = setTimeout(() => {
      managedNominees(category.key, query, offset, controller.signal)
        .then(result => { if (!controller.signal.aborted) setPage(result); })
        .catch(e => { if (!controller.signal.aborted) setError(e.message); });
    }, 180);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [category.key, query, offset, version]);

  async function save(hidden, value) {
    setBusy(true);
    setError('');
    try {
      await moderateNominee(category.key, { id: item.id, label: value, hidden });
      setNotice(hidden !== item.hidden ? (hidden ? 'Номинант скрыт' : 'Номинант возвращён') : 'Подпись сохранена');
      setItem(null);
      setVersion(v => v + 1);
      refresh();
    } catch (e) { setError(e.message); }
    finally { setBusy(false); }
  }

  return <dialog ref={dialog} className="car-proposals nominee-manager" aria-label="Управление номинантами"
    onCancel={e => { if (busy) e.preventDefault(); }} onClose={close}>
    <header><h2>{category.title} · Номинанты</h2>
      <button className="ghost-btn" disabled={busy} onClick={() => dialog.current.close()}>Закрыть</button>
    </header>
    {item ? <section>
      <p>Исходный вариант · {item.original}</p>
      <form onSubmit={e => { e.preventDefault(); save(item.hidden, label); }}>
        <label>Подпись в этой номинации
          <input maxLength={120} value={label} disabled={busy} placeholder="Оставьте пустым для исходного названия"
            onChange={e => setLabel(e.target.value)} />
        </label>
        <p>Подпись не меняет Twitch-аккаунт, ссылку или голоса. Скрытый вариант нельзя поддержать. Его голоса вернутся в подсчёт после восстановления.</p>
        <footer>
          <button type="button" className="ghost-btn" disabled={busy} onClick={() => { setItem(null); setError(''); }}>Назад</button>
          <button type="button" className="outline-btn" disabled={busy || label !== item.label}
            onClick={() => save(!item.hidden, item.label)}>{item.hidden ? 'Вернуть' : 'Убрать из голосования'}</button>
          <button className="primary-btn" disabled={busy || label === item.label}>Сохранить</button>
        </footer>
      </form>
    </section> : <>
      <p>Выберите номинанта, чтобы изменить подпись, скрыть или вернуть его.</p>
      <input aria-label="Поиск номинанта" placeholder="Поиск по имени или названию" value={query} maxLength={120}
        onChange={e => { setQuery(e.target.value); setOffset(0); setNotice(''); }} />
      {notice && <p role="status">{notice}</p>}
      <div className="car-proposal-list" key={offset + ':' + version}>
        {!page && !error && <p>Загрузка…</p>}
        {page?.data.length === 0 && <p>Номинантов не найдено</p>}
        {page?.data.map(n => <button key={n.id} onClick={() => { setItem(n); setLabel(n.label); setNotice(''); }}>
          <span>{n.label || n.original}<small>{n.hidden && 'Скрыт · '}Голосов зрителей · {n.votes}</small></span>
          <strong>Изменить</strong>
        </button>)}
      </div>
      <footer>
        <button className="ghost-btn" disabled={!offset} onClick={() => setOffset(offset - 20)}>Назад</button>
        <button className="ghost-btn" disabled={!page?.more} onClick={() => setOffset(offset + 20)}>Далее</button>
      </footer>
    </>}
    {error && <p role="alert">{error}</p>}
  </dialog>;
}
