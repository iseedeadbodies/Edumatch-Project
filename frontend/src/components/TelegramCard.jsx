import { useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { ErrorBox } from './ui';

// TelegramCard — привязка Telegram через одноразовую ссылку и переключатель уведомлений.
function TelegramCard({ user, onChanged }) {
  const [link, setLink] = useState(null);
  const [error, setError] = useState('');

  const createLink = async () => {
    setError('');
    try { setLink((await api.post('/telegram/link')).data); } catch (e) { setError(errorMessage(e)); }
  };
  const unlink = async () => {
    if (!window.confirm('Отвязать Telegram?')) return;
    try { await api.delete('/telegram/link'); setLink(null); onChanged('Telegram отвязан'); } catch (e) { setError(errorMessage(e)); }
  };
  const toggle = async () => {
    try {
      await api.put('/users/me/notifications', { enabled: !user.notifications_enabled });
      onChanged(user.notifications_enabled ? 'Уведомления выключены' : 'Уведомления включены');
    } catch (e) { setError(errorMessage(e)); }
  };

  return (
    <div className="card">
      <h2>📲 Telegram</h2>
      <ErrorBox error={error} />
      {user.telegram_linked ? (
        <div className="stack">
          <span className="badge badge-success" style={{ alignSelf: 'flex-start' }}>Telegram привязан</span>
          <p className="muted small">Приглашения приходят с кнопками «Принять / Отказаться». Команды бота: /projects, /invites, /on, /off.</p>
          <label style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
            <input type="checkbox" style={{ width: 'auto' }} checked={user.notifications_enabled} onChange={toggle} /> получать уведомления
          </label>
          <div className="row">
            <button className="btn btn-secondary btn-sm" onClick={() => onChanged('Статус обновлён')}>Обновить</button>
            <button className="btn btn-danger btn-sm" onClick={unlink}>Отвязать</button>
          </div>
        </div>
      ) : (
        <div className="stack">
          <p className="muted small">Привяжите Telegram, чтобы получать приглашения и напоминания о дедлайнах. Ссылка одноразовая и действует ограниченное время.</p>
          {link ? (
            <>
              <a className="btn" href={link.url} target="_blank" rel="noreferrer">Открыть бота и нажать «Start»</a>
              <p className="muted small">Ссылка действует до {new Date(link.expires_at).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })}. После привязки нажмите «Проверить».</p>
              <button className="btn btn-secondary btn-sm" style={{ alignSelf: 'flex-start' }} onClick={() => onChanged('Статус обновлён')}>Проверить</button>
            </>
          ) : <button className="btn" style={{ alignSelf: 'flex-start' }} onClick={createLink}>Привязать Telegram</button>}
        </div>
      )}
    </div>
  );
}

export default TelegramCard;
