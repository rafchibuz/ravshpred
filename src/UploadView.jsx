import React, { useEffect, useRef, useState } from 'react';
import { Check, Plus, Upload } from 'lucide-react';
import { uploadsEnabled, uploadFile } from './api.js';
import { copyClip } from './SharedVideo.jsx';
import './upload.css';

export default function UploadView({ navigate, onSubmit, commentLimit }) {
  const [enabled, setEnabled] = useState(null);
  const [file, setFile] = useState(null);
  const [preview, setPreview] = useState('');
  const [title, setTitle] = useState('');
  const [comment, setComment] = useState('');
  const [error, setError] = useState('');
  const [progress, setProgress] = useState(null);
  const [sent, setSent] = useState(null);
  const [message, setMessage] = useState('');
  const [tooLong, setTooLong] = useState(false);
  const [dragging, setDragging] = useState(false);
  const receipt = useRef('');
  const busy = progress !== null;

  useEffect(() => {
    uploadsEnabled().then(setEnabled).catch(() => setEnabled(false));
  }, []);

  useEffect(() => {
    if (!file) return;
    const url = URL.createObjectURL(file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);

  function pick(picked) {
    if (!picked || busy || !enabled) return;
    setError('');
    if (!/\.(mp4|mov|webm|mkv)$/i.test(picked.name)) return setError('Выберите MP4, MOV, WebM или MKV.');
    if (!picked.size || picked.size > 200 * 1024 * 1024) return setError('Выберите непустой файл до 200 МБ.');
    setTitle(picked.name.replace(/\.[^.]*$/, '').slice(0, 160));
    setTooLong(false);
    setFile(picked);
    receipt.current = '';
  }

  async function submit(event) {
    event.preventDefault();
    if (busy || !file || !title.trim() || tooLong || !enabled) return;
    setError('');
    setProgress(0);
    try {
      if (!receipt.current) receipt.current = await uploadFile(file, setProgress);
      const video = await onSubmit({ receipt: receipt.current, title: title.trim(), comment: comment.trim(), sourceType: 'upload' });
      setSent(video);
    } catch (e) {
      if (e.code === 'invalid') receipt.current = '';
      setError(e.message || 'Не удалось отправить видео.');
    } finally { setProgress(null); }
  }

  if (sent) return <main className="main-content narrow">
    <div className="success-panel">
      <div className="success-icon"><Check /></div>
      <h2>Видео опубликовано</h2>
      {sent.shareCode && <><p><a href={'/' + sent.shareCode}>{location.origin}/{sent.shareCode}</a></p>
        <button className="ghost-btn" onClick={() => copyClip(sent.shareCode, setMessage)}>{message || 'Скопировать ссылку'}</button></>}
      <button className="primary-btn" onClick={() => navigate('profile')}>Открыть профиль</button>
    </div>
  </main>;

  return <main className="main-content file-page">
    <section className="page-heading">
      <div><div className="eyebrow">ПРЕДЛОЖКА · ВИДЕО</div>
        <h1>Загрузить файл</h1>
        <p>Видео сразу появится в предложке и будет доступно по ссылке 30 дней.</p>
      </div>
    </section>
    <form className="panel file-form" onSubmit={submit}>
      {enabled === null ? <p role="status">Проверяем доступность загрузки…</p> :
        !enabled ? <p role="status">Видеосервер пока не подключён. Можно предложить видео по ссылке.</p> : <>
          {preview && <video src={preview} controls playsInline preload="metadata"
            onLoadedMetadata={(e) => setTooLong(Number.isFinite(e.target.duration) && e.target.duration > 180)} />}
          <label className={['file-pick', file && 'compact', dragging && 'dragging'].filter(Boolean).join(' ')}
            onDragOver={(e) => { e.preventDefault(); setDragging(true); }} onDragLeave={() => setDragging(false)}
            onDrop={(e) => { e.preventDefault(); setDragging(false); pick(e.dataTransfer.files[0]); }}>
            <input type="file" accept=".mp4,.mov,.webm,.mkv" disabled={busy} onChange={(e) => {
              pick(e.target.files[0]); e.target.value = '';
            }} />
            <span><Plus size={file ? 20 : 32} /></span>
            <strong>{file ? 'Заменить файл' : 'Выберите видео или перетащите его сюда'}</strong>
            <small>{file ? (file.size / 1048576).toFixed(1) + ' МБ' : 'MP4, MOV, WebM, MKV · до 200 МБ и 3 минут'}</small>
          </label>
          {file && <>
            <label>Название<input value={title} required maxLength={160} disabled={busy} onChange={(e) => setTitle(e.target.value)} /></label>
            <label>Комментарий · необязательно<input value={comment} maxLength={commentLimit} disabled={busy} onChange={(e) => setComment(e.target.value)} /></label>
          </>}
          {(tooLong || error) && <div role="alert" className="form-error">{tooLong ? 'Видео длиннее 3 минут.' : error}</div>}
          {busy && <div role="status"><progress value={progress} max="100" />
            <small>{progress < 100 ? 'Загрузка ' + progress + '%' : 'Обрабатываем видео…'} Оставьте страницу открытой.</small></div>}
        </>}
      <div className="file-actions">
        <button type="button" className="ghost-btn" disabled={busy} onClick={() => navigate('submit')}>Другие способы</button>
        {file && <button className="primary-btn" disabled={busy || tooLong || !title.trim()}><Upload size={16}/> Опубликовать видео</button>}
      </div>
    </form>
  </main>;
}
