import { useEffect, useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import ProfileView from '../components/ProfileView';
import TelegramCard from '../components/TelegramCard';
import { ErrorBox, Hero, Loader, SkillChip, SuccessBox } from '../components/ui';
import { EVIDENCE_LABELS } from '../lib/labels';

function ProfileForm({ user, onSaved }) {
  const [form, setForm] = useState({
    full_name: user.full_name, university: user.university, course: user.course, about_me: user.about_me,
    github_url: user.github_url, portfolio_url: user.portfolio_url, hours_per_week: user.hours_per_week,
  });
  const [error, setError] = useState('');
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  const submit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      await api.put('/users/me', { ...form, course: Number(form.course), hours_per_week: Number(form.hours_per_week) });
      onSaved('Профиль сохранён');
    } catch (err) { setError(errorMessage(err)); }
  };

  return (
    <form className="card form" onSubmit={submit}>
      <h2>✏️ Личные данные</h2>
      <ErrorBox error={error} />
      <div className="form-row">
        <label>Имя и фамилия<input required value={form.full_name} onChange={set('full_name')} /></label>
        <label>Вуз<input value={form.university} onChange={set('university')} /></label>
      </div>
      <div className="form-row">
        <label>Курс<input type="number" min={0} max={6} value={form.course} onChange={set('course')} /></label>
        <label>Часов в неделю на проекты<input type="number" min={0} max={60} value={form.hours_per_week} onChange={set('hours_per_week')} /></label>
      </div>
      <div className="form-row">
        <label>GitHub<input type="url" placeholder="https://github.com/…" value={form.github_url} onChange={set('github_url')} /></label>
        <label>Сайт-портфолио<input type="url" placeholder="https://…" value={form.portfolio_url} onChange={set('portfolio_url')} /></label>
      </div>
      <label>О себе<textarea value={form.about_me} onChange={set('about_me')} /></label>
      <button className="btn" style={{ alignSelf: 'flex-start' }}>Сохранить</button>
    </form>
  );
}

function SkillsEditor({ user, onSaved }) {
  const [catalog, setCatalog] = useState([]);
  const [form, setForm] = useState({ skill: '', level: 3, evidence_type: '', evidence_url: '' });
  const [error, setError] = useState('');

  useEffect(() => { api.get('/skills').then((r) => setCatalog(r.data.skills)).catch(() => {}); }, []);

  const save = async (e) => {
    e.preventDefault();
    setError('');
    try {
      await api.put('/users/me/skills', { ...form, level: Number(form.level), evidence_url: form.evidence_type ? form.evidence_url : '' });
      setForm({ skill: '', level: 3, evidence_type: '', evidence_url: '' });
      onSaved('Навык сохранён');
    } catch (err) { setError(errorMessage(err)); }
  };

  const edit = (s) => setForm({ skill: s.skill, level: s.level, evidence_type: s.evidence_type === 'peer_review' ? '' : s.evidence_type, evidence_url: s.evidence_url });

  const remove = async (s) => {
    if (!window.confirm(`Удалить навык ${s.skill}?`)) return;
    try { await api.delete(`/users/me/skills/${s.skill_id}`); onSaved('Навык удалён'); } catch (err) { setError(errorMessage(err)); }
  };

  return (
    <div className="card">
      <h2>🛠️ Мои навыки</h2>
      <p className="muted small">Уровень 1–5. Приложите ссылку на GitHub, портфолио или сертификат — куратор подтвердит навык. Подтверждённый навык сильнее влияет на подбор. Навыки также подтверждаются автоматически по итогам peer review.</p>
      <ErrorBox error={error} />
      <div className="stack mt">
        {(user.skills || []).map((s) => (
          <div key={s.skill_id} className="spread">
            <div className="row"><SkillChip skill={s} /><span className="muted small">{s.verified ? `подтверждён (${EVIDENCE_LABELS[s.evidence_type]})` : s.evidence_type ? 'на проверке' : ''}</span></div>
            <div className="row">
              <button className="btn btn-ghost btn-sm" onClick={() => edit(s)}>Изменить</button>
              <button className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} onClick={() => remove(s)}>Удалить</button>
            </div>
          </div>
        ))}
      </div>
      <form className="form mt" onSubmit={save}>
        <datalist id="my-skills">{catalog.map((s) => <option key={s.id} value={s.name} />)}</datalist>
        <div className="form-row">
          <label>Навык<input list="my-skills" required value={form.skill} onChange={(e) => setForm({ ...form, skill: e.target.value })} placeholder="React" /></label>
          <label>Уровень<select value={form.level} onChange={(e) => setForm({ ...form, level: e.target.value })}>{[1, 2, 3, 4, 5].map((l) => <option key={l} value={l}>{l}</option>)}</select></label>
          <label>Подтверждение
            <select value={form.evidence_type} onChange={(e) => setForm({ ...form, evidence_type: e.target.value })}>
              <option value="">нет</option><option value="github">GitHub</option><option value="portfolio">Портфолио</option><option value="certificate">Сертификат</option>
            </select>
          </label>
        </div>
        {form.evidence_type && <label>Ссылка на доказательство<input type="url" required value={form.evidence_url} onChange={(e) => setForm({ ...form, evidence_url: e.target.value })} placeholder="https://…" /></label>}
        <button className="btn" style={{ alignSelf: 'flex-start' }}>Сохранить навык</button>
      </form>
    </div>
  );
}

function PortfolioEditor({ user, onSaved }) {
  const [form, setForm] = useState({ title: '', url: '', description: '' });
  const [error, setError] = useState('');

  const add = async (e) => {
    e.preventDefault();
    setError('');
    try { await api.post('/users/me/portfolio', form); setForm({ title: '', url: '', description: '' }); onSaved('Работа добавлена'); } catch (err) { setError(errorMessage(err)); }
  };
  const remove = async (p) => {
    if (!window.confirm(`Удалить «${p.title}»?`)) return;
    try { await api.delete(`/users/me/portfolio/${p.id}`); onSaved('Работа удалена'); } catch (err) { setError(errorMessage(err)); }
  };

  return (
    <div className="card">
      <h2>💼 Портфолио</h2>
      <ErrorBox error={error} />
      <div className="stack">
        {(user.portfolio || []).map((p) => (
          <div key={p.id} className="spread">
            <div><strong>{p.url ? <a href={p.url} target="_blank" rel="noreferrer">{p.title}</a> : p.title}</strong><div className="muted small">{p.description}</div></div>
            <button className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} onClick={() => remove(p)}>Удалить</button>
          </div>
        ))}
      </div>
      <form className="form mt" onSubmit={add}>
        <div className="form-row">
          <label>Название<input required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></label>
          <label>Ссылка<input type="url" value={form.url} onChange={(e) => setForm({ ...form, url: e.target.value })} placeholder="https://…" /></label>
        </div>
        <label>Описание<input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} /></label>
        <button className="btn btn-secondary" style={{ alignSelf: 'flex-start' }}>+ Добавить работу</button>
      </form>
    </div>
  );
}

function Profile() {
  const { user, refreshUser } = useAuth();
  const [notice, setNotice] = useState('');
  const [editing, setEditing] = useState(false);

  if (!user) return <Loader />;

  const saved = async (text) => {
    await refreshUser();
    setNotice(text);
    setEditing(false);
  };

  return (
    <div className="container">
      <Hero title="👤 Мой профиль" subtitle="Навыки, портфолио и Telegram — всё, что помогает попасть в команду">
        <button className="btn" onClick={() => setEditing(!editing)}>{editing ? '👁️ Просмотр' : '✏️ Редактировать данные'}</button>
      </Hero>
      <SuccessBox text={notice} />
      <div className="two-col mt">
        <div className="stack">
          {editing ? <ProfileForm user={user} onSaved={saved} /> : <ProfileView user={user} />}
        </div>
        <div className="stack">
          <TelegramCard user={user} onChanged={saved} />
          {user.role === 'student' && <SkillsEditor user={user} onSaved={saved} />}
          {user.role === 'student' && <PortfolioEditor user={user} onSaved={saved} />}
          <div className="card"><h3>📧 Email</h3><p className="muted">{user.email}</p></div>
        </div>
      </div>
    </div>
  );
}

export default Profile;
