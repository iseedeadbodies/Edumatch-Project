import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { Avatar, ErrorBox, Hero, Loader, SkillChip } from '../components/ui';

function Students() {
  const [filters, setFilters] = useState({ q: '', skill: '', min_level: 1, verified: false });
  const [users, setUsers] = useState(null);
  const [skills, setSkills] = useState([]);
  const [error, setError] = useState('');

  useEffect(() => { api.get('/skills').then((r) => setSkills(r.data.skills)).catch(() => {}); }, []);

  useEffect(() => {
    const t = setTimeout(() => {
      api.get('/users', { params: { role: 'student', q: filters.q, skill: filters.skill, min_level: filters.min_level, verified: filters.verified || undefined } })
        .then((r) => { setUsers(r.data.users); setError(''); })
        .catch((e) => setError(errorMessage(e)));
    }, 250);
    return () => clearTimeout(t);
  }, [filters]);

  return (
    <div className="container">
      <Hero title="👥 Студенты" subtitle="Ищите участников по имени, вузу, навыкам и уровню" />
      <div className="card form-row" style={{ marginBottom: 20 }}>
        <label>Поиск<input value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })} placeholder="Имя или вуз" /></label>
        <label>Навык
          <select value={filters.skill} onChange={(e) => setFilters({ ...filters, skill: e.target.value })}>
            <option value="">Любой</option>{skills.map((s) => <option key={s.id} value={s.name}>{s.name}</option>)}
          </select>
        </label>
        <label>Мин. уровень
          <select value={filters.min_level} disabled={!filters.skill} onChange={(e) => setFilters({ ...filters, min_level: e.target.value })}>{[1, 2, 3, 4, 5].map((l) => <option key={l}>{l}</option>)}</select>
        </label>
        <label style={{ flexDirection: 'row', alignItems: 'center', marginTop: 22 }}>
          <input type="checkbox" style={{ width: 'auto' }} disabled={!filters.skill} checked={filters.verified} onChange={(e) => setFilters({ ...filters, verified: e.target.checked })} /> только подтверждённый
        </label>
      </div>
      <ErrorBox error={error} />
      {!users && !error && <Loader />}
      {users && users.length === 0 && <div className="card empty">Никого не нашли</div>}
      <div className="grid">
        {users?.map((u) => (
          <Link key={u.id} to={`/users/${u.id}`} className="card card-link">
            <div className="row" style={{ gap: 12 }}><Avatar name={u.full_name} /><h3 style={{ margin: 0 }}>{u.full_name}</h3></div>
            <p className="muted small" style={{ marginTop: 8 }}>{[u.university, u.course ? `${u.course} курс` : '', u.hours_per_week ? `${u.hours_per_week} ч/нед` : ''].filter(Boolean).join(' · ')}</p>
            <div className="row mt">{u.skills.slice(0, 6).map((s) => <SkillChip key={s.skill_id} skill={s} />)}</div>
          </Link>
        ))}
      </div>
    </div>
  );
}

export default Students;
