import { useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import { ErrorBox, Loader, StatusBadge } from '../components/ui';
import { formatDate, PROJECT_STATUS } from '../lib/labels';

function ProjectCard({ p }) {
  const skills = [...new Set(p.roles.flatMap((r) => r.requirements.map((q) => q.skill)))];
  const open = p.roles.reduce((n, r) => n + Math.max(0, r.slots - r.filled), 0);
  return (
    <Link to={`/projects/${p.id}`} className="card card-link">
      <div className="spread"><StatusBadge status={p.status} /><span className="muted small">до {formatDate(p.deadline)}</span></div>
      <h3 style={{ margin: '10px 0 6px' }}>{p.title}</h3>
      <p className="muted" style={{ display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden' }}>{p.description || 'Без описания'}</p>
      <div className="row mt">{skills.slice(0, 6).map((s) => <span key={s} className="chip">{s}</span>)}</div>
      <div className="spread mt small muted">
        <span>Автор: {p.owner_name}</span>
        <span>Ролей: {p.roles.length}{p.status === 'recruiting' ? ` · свободно мест: ${open}` : ''}</span>
      </div>
    </Link>
  );
}

function Projects() {
  const { user } = useAuth();
  const [params, setParams] = useSearchParams();
  const [data, setData] = useState(null);
  const [skills, setSkills] = useState([]);
  const [error, setError] = useState('');
  const [q, setQ] = useState(params.get('q') || '');

  const filters = Object.fromEntries(params.entries());
  const page = Number(filters.page || 1);

  useEffect(() => {
    api.get('/skills').then((r) => setSkills(r.data.skills)).catch(() => {});
  }, []);

  useEffect(() => {
    api.get('/projects', { params: filters })
      .then((r) => { setData(r.data); setError(''); })
      .catch((e) => setError(errorMessage(e)));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  const setFilter = (key, value) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value); else next.delete(key);
    if (key !== 'page') next.delete('page');
    setParams(next);
  };

  const pages = data ? Math.max(1, Math.ceil(data.total / data.page_size)) : 1;

  return (
    <div className="container">
      <div className="page-head">
        <div>
          <h1>Проекты</h1>
          <p>Найдите проект по навыкам или соберите свою команду</p>
        </div>
        {(user.role === 'author' || user.role === 'admin') && <Link to="/projects/new" className="btn">+ Новый проект</Link>}
      </div>

      <div className="card" style={{ marginBottom: 20 }}>
        <form className="form-row" onSubmit={(e) => { e.preventDefault(); setFilter('q', q.trim()); }}>
          <label>Поиск
            <input placeholder="Название или описание" value={q} onChange={(e) => setQ(e.target.value)} onBlur={() => setFilter('q', q.trim())} />
          </label>
          <label>Статус
            <select value={filters.status || ''} onChange={(e) => setFilter('status', e.target.value)}>
              <option value="">Все</option>
              {Object.entries(PROJECT_STATUS).map(([k, v]) => <option key={k} value={k}>{v.label}</option>)}
            </select>
          </label>
          <label>Навык
            <select value={filters.skill || ''} onChange={(e) => setFilter('skill', e.target.value)}>
              <option value="">Любой</option>
              {skills.map((s) => <option key={s.id} value={s.name}>{s.name}</option>)}
            </select>
          </label>
          <label>Показать
            <select value={filters.mine || ''} onChange={(e) => setFilter('mine', e.target.value)}>
              <option value="">Все проекты</option>
              <option value="member">Где я участвую</option>
              {user.role !== 'student' && <option value="owner">Мои проекты</option>}
            </select>
          </label>
        </form>
      </div>

      <ErrorBox error={error} />
      {!data && !error && <Loader />}
      {data && data.projects.length === 0 && <div className="card empty">Проектов по этим условиям нет</div>}
      {data && data.projects.length > 0 && (
        <>
          <p className="muted" style={{ marginBottom: 12 }}>Найдено: {data.total}</p>
          <div className="grid">{data.projects.map((p) => <ProjectCard key={p.id} p={p} />)}</div>
          {pages > 1 && (
            <div className="row mt" style={{ justifyContent: 'center' }}>
              <button className="btn btn-secondary btn-sm" disabled={page <= 1} onClick={() => setFilter('page', String(page - 1))}>←</button>
              <span className="muted">{page} из {pages}</span>
              <button className="btn btn-secondary btn-sm" disabled={page >= pages} onClick={() => setFilter('page', String(page + 1))}>→</button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default Projects;
