import { useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import { ErrorBox, Hero, Loader, Stat, StatusBadge } from '../components/ui';
import { formatDate, PROJECT_STATUS } from '../lib/labels';

function ProjectCard({ p }) {
  const roles = p.roles || [];
  const skills = [...new Set(roles.flatMap((r) => (r.requirements || []).map((q) => q.skill)))];
  const open = roles.reduce((n, r) => n + Math.max(0, r.slots - r.filled), 0);
  return (
    <Link to={`/projects/${p.id}`} className={`card card-link project-card status-${p.status}`}>
      <div className="spread"><StatusBadge status={p.status} /><span className="muted small">📅 {formatDate(p.deadline)}</span></div>
      <h3 style={{ margin: '12px 0 6px', fontSize: 18 }}>{p.title}</h3>
      <p className="muted" style={{ display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden' }}>{p.description || 'Без описания'}</p>
      <div className="row" style={{ margin: '12px 0' }}>{skills.slice(0, 6).map((s) => <span key={s} className="chip">{s}</span>)}</div>
      <div className="spread small muted card-foot">
        <span>👤 {p.owner_name}</span>
        <span>🧩 ролей: {roles.length}{p.status === 'recruiting' ? ` · 🪑 мест: ${open}` : ''}</span>
      </div>
    </Link>
  );
}

function useStats() {
  const [stats, setStats] = useState(null);
  useEffect(() => {
    Promise.all([
      api.get('/projects'), api.get('/projects', { params: { status: 'recruiting' } }),
      api.get('/projects', { params: { mine: 'member' } }), api.get('/invitations/me'),
    ]).then(([all, rec, mine, inv]) => setStats({
      all: all.data.total, recruiting: rec.data.total, mine: mine.data.total,
      pending: (inv.data.invitations || []).filter((i) => i.status === 'pending').length,
    })).catch(() => {});
  }, []);
  return stats;
}

function Projects() {
  const { user } = useAuth();
  const [params, setParams] = useSearchParams();
  const [data, setData] = useState(null);
  const [skills, setSkills] = useState([]);
  const [error, setError] = useState('');
  const [q, setQ] = useState(params.get('q') || '');
  const stats = useStats();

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
      <Hero title={`Привет, ${user.full_name.split(' ')[0]}! 👋`}
        subtitle={user.role === 'student' ? 'Найдите проект по своим навыкам и откликнитесь на роль' : 'Создайте проект, опишите роли — и мы подберём команду'}>
        {(user.role === 'author' || user.role === 'admin') && <Link to="/projects/new" className="btn">✨ Новый проект</Link>}
        <Link to="/profile" className="btn btn-outline">👤 Мой профиль</Link>
      </Hero>

      {stats && (
        <div className="stats">
          <Stat icon="🚀" value={stats.all} label="Всего проектов" />
          <Stat icon="🔍" value={stats.recruiting} label="Идёт набор" color="#0284c7" />
          <Stat icon="🤝" value={stats.mine} label="Мои проекты" color="#059669" />
          <Stat icon="📩" value={stats.pending} label="Ждут ответа" color="#d97706" />
        </div>
      )}

      <div className="card" style={{ marginBottom: 20 }}>
        <h3 style={{ marginBottom: 12 }}>🔎 Поиск и фильтры</h3>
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
      {data && data.projects.length === 0 && <div className="card empty"><div style={{ fontSize: 44 }}>🔭</div><p className="mt">Проектов по этим условиям нет</p></div>}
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
