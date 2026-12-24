import React, { useEffect, useState } from 'react';
import { Link2 } from 'lucide-react';
import { sharedVideo } from './api.js';
import './shared.css';

export async function copyClip(code, notify) {
  const url = new URL('/' + code, location.origin).href;
  try {
    await navigator.clipboard.writeText(url);
    notify('Ссылка скопирована');
  } catch {
    window.prompt('Скопируйте ссылку', url);
  }
}

// Minimal public page, without the portal's session, feed and notification requests.
export function SharedVideo({ code }) {
  const [clip, setClip] = useState(null);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  useEffect(() => {
    sharedVideo(code).then(setClip).catch(() => setError('Видео недоступно или срок хранения истёк.'));
  }, [code]);
  return <main className="shared-page">
    {clip?.platform === 'upload' ? <a href="/#/community">RAVSHANN / Предложка</a> : <a href="/#/ravshtok">RAVSHANN / RavshTOK</a>}
    {error ? <p role="alert">{error}</p> : !clip ? <p>Загружаем видео…</p> : <>
      <video playsInline controls preload="metadata" src={clip.url} onError={() => setError('Не удалось воспроизвести видео. Обновите страницу.')} />
      <div>
        <section><h1>{clip.title}</h1><span>{clip.author}</span></section>
        <button className="primary-btn" onClick={() => copyClip(code, setMessage)}><Link2 size={16} />{message || 'Скопировать ссылку'}</button>
      </div>
    </>}
  </main>;
}
