import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import InvitationList from '../components/InvitationList';
import MatchingTab from '../components/MatchingTab';
import ReviewsTab from '../components/ReviewsTab';
import RoleEditor from '../components/RoleEditor';
import { Avatar, ErrorBox, Loader, StatusBadge, SuccessBox } from '../components/ui';
import { formatDate, STATUS_ACTIONS } from '../lib/labels';

function ApplyButton({ project, role, onDone, onError }) {
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState('');
  const send = async (e) => {
    e.preventDefault();
    try {
      await api.post(`/projects/${project.id}/applications`, { role_id: role.id, message });
      setOpen(false);
      onDone(`Отклик на роль «${role.title}» отправлен автору`);
    } catch (err) { onError(errorMessage(err)); }
  };
  if (!open) return <button className="btn btn-sm" onClick={() => setOpen(true)}>Откликнуться</button>;
  return (
    <form className="row" onSubmit={send} style={{ width: '100%' }}>
      <input style={{ flex: 1 }} placeholder="Пара слов о себе (необязательно)" value={message} onChange={(e) => setMessage(e.target.value)} />
      <button className="btn btn-sm">Отправить</button>
      <button type="button" className="btn btn-sm btn-secondary" onClick={() => setOpen(false)}>Отмена</button>
    </form>
  );
}

function RolesTab({ project, canEdit, reload, canApply, onNotice }) {
  const [skills, setSkills] = useState([]);
  const [editing, setEditing] = useState(null); // null | 'new' | role
  const [error, setError] = useState('');
  const editableStatus = ['draft', 'recruiting'].includes(project.status);

  useEffect(() => { api.get('/skills').then((r) => setSkills(r.data.skills)).catch(() => {}); }, []);

  const remove = async (role) => {
    if (!window.confirm(`Удалить роль «${role.title}»?`)) return;
    try {
      await api.delete(`/projects/${project.id}/roles/${role.id}`);
      reload();
    } catch (e) { setError(errorMessage(e)); }
  };

  return (
    <div className="stack">
      <ErrorBox error={error} />
      {project.roles.length === 0 && <div className="card empty">Роли ещё не добавлены</div>}
      {project.roles.map((r) => editing?.id === r.id ? (
        <RoleEditor key={r.id} projectId={project.id} role={r} skills={skills} onCancel={() => setEditing(null)} onSaved={() => { setEditing(null); reload(); }} />
      ) : (
        <div key={r.id} className="card">
          <div className="spread">
            <h3>🧩 {r.title}</h3>
            <div className="row">
              <span className={r.filled >= r.slots ? 'badge badge-success' : 'badge badge-info'}>занято {r.filled} из {r.slots}</span>
              <span className="badge">{r.hours_per_week} ч/нед</span>
            </div>
          </div>
          {r.description && <p className="muted">{r.description}</p>}
          <div className="table-wrap mt">
            <table>
              <thead><tr><th>Навык</th><th>Мин. уровень</th><th>Вес</th></tr></thead>
              <tbody>{r.requirements.map((q) => <tr key={q.skill_id}><td>{q.skill}</td><td>{q.min_level}/5</td><td>{q.weight}</td></tr>)}</tbody>
            </table>
          </div>
          {canApply && r.filled < r.slots && (
            <div className="row mt"><ApplyButton project={project} role={r} onDone={onNotice} onError={setError} /></div>
          )}
          {canEdit && editableStatus && (
            <div className="row mt">
              <button className="btn btn-secondary btn-sm" onClick={() => setEditing(r)}>Изменить</button>
              <button className="btn btn-danger btn-sm" onClick={() => remove(r)}>Удалить</button>
            </div>
          )}
        </div>
      ))}
      {canEdit && editableStatus && (editing === 'new'
        ? <RoleEditor projectId={project.id} skills={skills} onCancel={() => setEditing(null)} onSaved={() => { setEditing(null); reload(); }} />
        : <button className="btn" style={{ alignSelf: 'flex-start' }} onClick={() => setEditing('new')}>➕ Добавить роль</button>)}
    </div>
  );
}

function TeamTab({ project, canEdit, reload }) {
  const [error, setError] = useState('');
  const remove = async (m) => {
    if (!window.confirm(`Исключить ${m.full_name} из команды?`)) return;
    try { await api.delete(`/projects/${project.id}/team/${m.user_id}`); reload(); } catch (e) { setError(errorMessage(e)); }
  };
  if (project.team.length === 0) return <div className="card empty">В команде пока никого нет</div>;
  return (
    <div className="stack">
      <ErrorBox error={error} />
      {project.status !== 'recruiting' && project.status !== 'draft' && <div className="alert alert-success">Состав команды утверждён</div>}
      <div className="card table-wrap">
        <table>
          <thead><tr><th>Участник</th><th>Роль</th><th>С нами с</th><th></th></tr></thead>
          <tbody>{project.team.map((m) => (
            <tr key={m.user_id}>
              <td><Link to={`/users/${m.user_id}`} className="row"><Avatar name={m.full_name} size="sm" />{m.full_name}</Link></td><td>{m.role_title}</td><td>{formatDate(m.joined_at)}</td>
              <td>{canEdit && project.status === 'recruiting' && <button className="btn btn-danger btn-sm" onClick={() => remove(m)}>Исключить</button>}</td>
            </tr>
          ))}</tbody>
        </table>
      </div>
    </div>
  );
}

function ProjectInvitationsTab({ project, reload }) {
  const { user } = useAuth();
  const [items, setItems] = useState(null);
  const [error, setError] = useState('');
  const load = useCallback(() => api.get(`/projects/${project.id}/invitations`).then((r) => setItems(r.data.invitations)).catch((e) => setError(errorMessage(e))), [project.id]);
  useEffect(() => { load(); }, [load]);
  const act = async (inv, action) => {
    setError('');
    try { await api.post(`/invitations/${inv.id}/${action}`); load(); reload(); } catch (e) { setError(errorMessage(e)); }
  };
  if (!items) return error ? <ErrorBox error={error} /> : <Loader />;
  return <div className="stack"><ErrorBox error={error} /><InvitationList items={items} userId={user.id} onAction={act} showProject={false} /></div>;
}

// normalize защищает страницу от неполного ответа сервера.
function normalize(p) {
  return { ...p, team: p.team || [], roles: (p.roles || []).map((r) => ({ ...r, requirements: r.requirements || [] })) };
}

function ProjectDetail() {
  const { id } = useParams();
  const { user } = useAuth();
  const navigate = useNavigate();
  const [project, setProject] = useState(null);
  const [tab, setTab] = useState('roles');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const load = useCallback(() => {
    api.get(`/projects/${id}`).then((r) => { setProject(normalize(r.data)); setError(''); }).catch((e) => setError(errorMessage(e)));
  }, [id]);

  useEffect(() => { load(); }, [load]);

  if (error && !project) return <div className="container"><ErrorBox error={error} /></div>;
  if (!project) return <Loader />;

  const isOwner = project.owner_id === user.id;
  const canEdit = isOwner || user.role === 'admin';
  const team = project.team || [];
  const isMember = team.some((m) => m.user_id === user.id);

  const changeStatus = async (status, label) => {
    if (!window.confirm(`${label}?`)) return;
    setError(''); setNotice('');
    try {
      const r = await api.post(`/projects/${id}/status`, { status });
      setProject(normalize(r.data));
      setNotice(`Статус изменён: ${label.toLowerCase()}`);
    } catch (e) { setError(errorMessage(e)); }
  };

  const remove = async () => {
    if (!window.confirm('Удалить проект безвозвратно?')) return;
    try { await api.delete(`/projects/${id}`); navigate('/projects'); } catch (e) { setError(errorMessage(e)); }
  };

  const isParticipant = isOwner || isMember;
  const tabs = [
    ['roles', '🧩 Роли'],
    canEdit && project.status === 'recruiting' && ['matching', '🎯 Подбор команды'],
    canEdit && ['invitations', '📩 Приглашения'],
    ['team', `👥 Команда (${team.length})`],
    (project.status === 'completed' || isParticipant) && ['reviews', '⭐ Peer review'],
  ].filter(Boolean);
  const canApply = user.role === 'student' && project.status === 'recruiting' && !isMember;

  return (
    <div className="container">
      <Link to="/projects" className="small" style={{ display: 'inline-block', marginBottom: 12 }}>← все проекты</Link>
      <div className="hero">
        <div className="row" style={{ position: 'relative' }}>
          <StatusBadge status={project.status} />
          <span style={{ opacity: 0.85, fontSize: 14 }}>👤 {project.owner_name}</span>
        </div>
        <h1 style={{ margin: '10px 0 6px' }}>{project.title}</h1>
        <p style={{ whiteSpace: 'pre-wrap' }}>{project.description || 'Без описания'}</p>
        <div className="row" style={{ position: 'relative', marginTop: 12, fontSize: 14, opacity: 0.9 }}>
          <span>🗓️ Начало: {formatDate(project.starts_on)}</span>
          <span>⏰ Дедлайн: {formatDate(project.deadline)}</span>
          <span>🧩 Ролей: {project.roles.length}</span>
          <span>👥 В команде: {team.length}</span>
        </div>
        <div className="hero-actions">
          {canEdit && STATUS_ACTIONS[project.status].map(([s, label]) => (
            <button key={s} className={s === 'cancelled' ? 'btn btn-outline btn-sm' : 'btn btn-sm'} onClick={() => changeStatus(s, label)}>{label}</button>
          ))}
          {canEdit && !['completed', 'cancelled'].includes(project.status) && <Link className="btn btn-outline btn-sm" to={`/projects/${id}/edit`}>✏️ Редактировать</Link>}
          {(isOwner || isMember || user.role === 'admin') && <Link className="btn btn-outline btn-sm" to={`/projects/${id}/chat`}>💬 Чат команды</Link>}
          {canEdit && <button className="btn btn-outline btn-sm" onClick={remove}>🗑️ Удалить</button>}
        </div>
      </div>

      <div className="stack" style={{ marginBottom: 12 }}>
        <ErrorBox error={error} />
        <SuccessBox text={notice} />
      </div>

      <div className="tabs" style={{ marginBottom: 16, overflowX: 'auto' }}>
        {tabs.map(([k, label]) => <button key={k} className={tab === k ? 'active' : ''} onClick={() => setTab(k)}>{label}</button>)}
      </div>
      {tab === 'roles' && <RolesTab project={project} canEdit={canEdit} reload={load} canApply={canApply} onNotice={(t) => { setNotice(t); setError(''); }} />}
      {tab === 'matching' && <MatchingTab project={project} reload={load} />}
      {tab === 'invitations' && <ProjectInvitationsTab project={project} reload={load} />}
      {tab === 'team' && <TeamTab project={project} canEdit={canEdit} reload={load} />}
      {tab === 'reviews' && <ReviewsTab project={project} />}
    </div>
  );
}

export default ProjectDetail;
