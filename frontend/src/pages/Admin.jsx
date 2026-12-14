import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import NotificationTable from '../components/NotificationTable';
import { ErrorBox, Hero, SuccessBox } from '../components/ui';
import { EVIDENCE_LABELS, ROLE_LABELS } from '../lib/labels';

function Verifications({ onError, onNotice }) {
  const [items, setItems] = useState([]);
  const load = useCallback(() => api.get('/admin/skill-verifications').then((r) => setItems(r.data.items)).catch((e) => onError(errorMessage(e))), [onError]);
  useEffect(() => { load(); }, [load]);

  const decide = async (it, action) => {
    try {
      await api.post(`/admin/skill-verifications/${it.user_id}/${it.skill_id}/${action}`);
      onNotice(action === 'approve' ? `Навык ${it.skill} подтверждён` : `Подтверждение ${it.skill} отклонено`);
      load();
    } catch (e) { onError(errorMessage(e)); }
  };

  return (
    <div className="card">
      <h2>✅ Подтверждение навыков</h2>
      {items.length === 0 ? <p className="muted">Заявок нет</p> : (
        <div className="table-wrap"><table>
          <thead><tr><th>Студент</th><th>Навык</th><th>Доказательство</th><th></th></tr></thead>
          <tbody>{items.map((it) => (
            <tr key={`${it.user_id}-${it.skill_id}`}>
              <td><Link to={`/users/${it.user_id}`}>{it.user_name}</Link></td>
              <td>{it.skill} · {it.level}/5</td>
              <td><a href={it.evidence_url} target="_blank" rel="noreferrer">{EVIDENCE_LABELS[it.evidence_type]}</a></td>
              <td className="row"><button className="btn btn-sm" onClick={() => decide(it, 'approve')}>Подтвердить</button><button className="btn btn-sm btn-danger" onClick={() => decide(it, 'reject')}>Отклонить</button></td>
            </tr>
          ))}</tbody>
        </table></div>
      )}
    </div>
  );
}

function Users({ onError, onNotice }) {
  const { user: me } = useAuth();
  const [users, setUsers] = useState([]);
  const [q, setQ] = useState('');
  const load = useCallback(() => api.get('/admin/users', { params: { q } }).then((r) => setUsers(r.data.users)).catch((e) => onError(errorMessage(e))), [q, onError]);
  useEffect(() => { const t = setTimeout(load, 250); return () => clearTimeout(t); }, [load]);

  const changeRole = async (u, role) => {
    try { await api.put(`/admin/users/${u.id}/role`, { role }); onNotice(`${u.full_name}: роль изменена на «${ROLE_LABELS[role]}»`); load(); } catch (e) { onError(errorMessage(e)); }
  };

  return (
    <div className="card">
      <div className="spread"><h2>👥 Пользователи</h2><input style={{ maxWidth: 260 }} placeholder="Поиск" value={q} onChange={(e) => setQ(e.target.value)} /></div>
      <div className="table-wrap mt"><table>
        <thead><tr><th>Имя</th><th>Вуз</th><th>Роль</th></tr></thead>
        <tbody>{users.map((u) => (
          <tr key={u.id}>
            <td><Link to={`/users/${u.id}`}>{u.full_name}</Link></td>
            <td>{u.university}</td>
            <td><select value={u.role} disabled={u.id === me.id} onChange={(e) => changeRole(u, e.target.value)}>
              {Object.entries(ROLE_LABELS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
            </select></td>
          </tr>
        ))}</tbody>
      </table></div>
    </div>
  );
}

function NotificationLog({ onError, onNotice }) {
  const [items, setItems] = useState([]);
  const [status, setStatus] = useState('');
  const load = useCallback(() => api.get('/admin/notifications', { params: { status } }).then((r) => setItems(r.data.notifications)).catch((e) => onError(errorMessage(e))), [status, onError]);
  useEffect(() => { load(); }, [load]);
  const retry = async (n) => {
    try { await api.post(`/notifications/${n.id}/retry`); onNotice('Уведомление поставлено в очередь'); load(); } catch (e) { onError(errorMessage(e)); }
  };
  return (
    <div className="stack">
      <div className="spread"><h2>🔔 Журнал уведомлений</h2>
        <select style={{ maxWidth: 200 }} value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">Все</option><option value="pending">В очереди</option><option value="sent">Доставлено</option><option value="failed">Ошибка</option><option value="skipped">Пропущено</option>
        </select>
      </div>
      <NotificationTable items={items} onRetry={retry} showUser />
    </div>
  );
}

function Admin() {
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const onError = useCallback((e) => { setError(e); setNotice(''); }, []);
  const onNotice = useCallback((n) => { setNotice(n); setError(''); }, []);
  return (
    <div className="container">
      <Hero title="🛡️ Кураторская" subtitle="Подтверждение навыков, роли пользователей и журнал уведомлений" />
      <div className="stack">
        <ErrorBox error={error} />
        <SuccessBox text={notice} />
        <Verifications onError={onError} onNotice={onNotice} />
        <Users onError={onError} onNotice={onNotice} />
        <NotificationLog onError={onError} onNotice={onNotice} />
      </div>
    </div>
  );
}

export default Admin;
