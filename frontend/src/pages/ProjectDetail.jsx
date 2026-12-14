import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import RoleEditor from '../components/RoleEditor';
import { ErrorBox, Loader, StatusBadge, SuccessBox } from '../components/ui';
import { formatDate, STATUS_ACTIONS } from '../lib/labels';

function RolesTab({ project, canEdit, reload }) {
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
            <h3>{r.title}</h3>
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
        : <button className="btn" style={{ alignSelf: 'flex-start' }} onClick={() => setEditing('new')}>+ Добавить роль</button>)}
    </div>
  );
}

function TeamTab({ project }) {
  if (project.team.length === 0) return <div className="card empty">В команде пока никого нет</div>;
  return (
    <div className="card table-wrap">
      <table>
        <thead><tr><th>Участник</th><th>Роль</th><th>С нами с</th></tr></thead>
        <tbody>{project.team.map((m) => (
          <tr key={m.user_id}><td><Link to={`/users/${m.user_id}`}>{m.full_name}</Link></td><td>{m.role_title}</td><td>{formatDate(m.joined_at)}</td></tr>
        ))}</tbody>
      </table>
    </div>
  );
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
    api.get(`/projects/${id}`).then((r) => { setProject(r.data); setError(''); }).catch((e) => setError(errorMessage(e)));
  }, [id]);

  useEffect(() => { load(); }, [load]);

  if (error && !project) return <div className="container"><ErrorBox error={error} /></div>;
  if (!project) return <Loader />;

  const isOwner = project.owner_id === user.id;
  const canEdit = isOwner || user.role === 'admin';
  const isMember = project.team.some((m) => m.user_id === user.id);

  const changeStatus = async (status, label) => {
    if (!window.confirm(`${label}?`)) return;
    setError(''); setNotice('');
    try {
      const r = await api.post(`/projects/${id}/status`, { status });
      setProject(r.data);
      setNotice(`Статус изменён: ${label.toLowerCase()}`);
    } catch (e) { setError(errorMessage(e)); }
  };

  const remove = async () => {
    if (!window.confirm('Удалить проект безвозвратно?')) return;
    try { await api.delete(`/projects/${id}`); navigate('/projects'); } catch (e) { setError(errorMessage(e)); }
  };

  const tabs = [
    ['roles', 'Роли'],
    ['team', `Команда (${project.team.length})`],
  ];

  return (
    <div className="container">
      <div className="card" style={{ marginBottom: 20 }}>
        <div className="spread">
          <StatusBadge status={project.status} />
          <span className="muted small">Автор: {project.owner_name}</span>
        </div>
        <h1 style={{ margin: '10px 0' }}>{project.title}</h1>
        <p style={{ whiteSpace: 'pre-wrap' }}>{project.description || 'Без описания'}</p>
        <div className="row mt muted small">
          <span>Начало: {formatDate(project.starts_on)}</span>
          <span>·</span>
          <span>Дедлайн: {formatDate(project.deadline)}</span>
        </div>
        <div className="row mt">
          {canEdit && STATUS_ACTIONS[project.status].map(([s, label]) => (
            <button key={s} className={s === 'cancelled' ? 'btn btn-danger btn-sm' : 'btn btn-sm'} onClick={() => changeStatus(s, label)}>{label}</button>
          ))}
          {canEdit && !['completed', 'cancelled'].includes(project.status) && <Link className="btn btn-secondary btn-sm" to={`/projects/${id}/edit`}>Редактировать</Link>}
          {canEdit && <button className="btn btn-danger btn-sm" onClick={remove}>Удалить</button>}
          {(isOwner || isMember || user.role === 'admin') && <Link className="btn btn-secondary btn-sm" to={`/projects/${id}/chat`}>Чат команды</Link>}
        </div>
      </div>

      <div className="stack" style={{ marginBottom: 12 }}>
        <ErrorBox error={error} />
        <SuccessBox text={notice} />
      </div>

      <div className="tabs">
        {tabs.map(([k, label]) => <button key={k} className={tab === k ? 'active' : ''} onClick={() => setTab(k)}>{label}</button>)}
      </div>
      {tab === 'roles' && <RolesTab project={project} canEdit={canEdit} reload={load} />}
      {tab === 'team' && <TeamTab project={project} />}
    </div>
  );
}

export default ProjectDetail;
