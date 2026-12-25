import React, { useEffect, useState } from 'react';
import { uploadHistory, setUploadBlock } from './api.js';

export default function UploadHistory({ notify }) {
  const [offset, setOffset] = useState(0);
  const [page, setPage] = useState(null);
  const [version, reload] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  useEffect(() => {
    let current = true;
    setError('');
    setPage(null);
    uploadHistory(offset).then(data => { if (current) setPage(data); })
      .catch(e => { if (current) setError(e.message); });
    return () => { current = false; };
  }, [offset, version]);

  async function toggle(item) {
    setBusy(true);
    try {
      await setUploadBlock(item.author, !item.blocked);
      reload(v => v + 1);
      notify(item.blocked ? 'Загрузка снова разрешена' : 'Загрузка файлов запрещена');
    } catch (e) { notify(e.message); }
    finally { setBusy(false); }
  }
  return <section className="panel owner-panel">
    <div className="panel-head"><h2>Загрузки файлов</h2>
      <button className="ghost-btn" disabled={busy} onClick={() => reload(v => v + 1)}>Обновить</button>
    </div>
    <p>Запрет действует только на новые загрузки. Уже опубликованные видео останутся доступны.</p>
    {error ? <p role="alert">{error}</p> : !page ? <p>Загружаем…</p> : !page.data.length ? <p>Загрузок пока нет</p> :
      page.data.map(item => <div key={item.id} className="file-log">
        <div><strong>@{item.login}</strong> · {new Date(item.created).toLocaleString('ru-RU')} · {item.seconds} с
          {item.bytes > 0 && ' · ' + (item.bytes / 1048576).toFixed(1) + ' МБ'}
          <div>{item.code ? <a href={'/' + item.code} target="_blank" rel="noreferrer">{item.title} ↗</a> : item.title + ' · недоступно'}</div>
        </div>
        {!item.owner && <button className="ghost-btn" disabled={busy} onClick={() => toggle(item)}>
          {item.blocked ? 'Разрешить загрузку' : 'Запретить загрузку'}
        </button>}
      </div>)}
    <div className="file-actions">
      {offset > 0 && <button className="ghost-btn" disabled={busy} onClick={() => setOffset(offset - 30)}>Назад</button>}
      {page?.more && <button className="ghost-btn" disabled={busy} onClick={() => setOffset(offset + 30)}>Далее</button>}
    </div>
  </section>;
}
