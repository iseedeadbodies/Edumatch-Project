import { useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { ErrorBox } from './ui';

const emptyReq = { skill: '', min_level: 3, weight: 1 };

// RoleEditor — форма роли проекта с требуемыми навыками, мин. уровнем, весом и часами.
function RoleEditor({ projectId, role, skills, onSaved, onCancel }) {
  const [form, setForm] = useState(() => role ? {
    title: role.title, description: role.description, hours_per_week: role.hours_per_week, slots: role.slots,
    requirements: role.requirements.map((q) => ({ skill: q.skill, min_level: q.min_level, weight: q.weight })),
  } : { title: '', description: '', hours_per_week: 10, slots: 1, requirements: [{ ...emptyReq }] });
  const [error, setError] = useState('');

  const setReq = (i, key, value) => {
    const requirements = form.requirements.map((q, j) => (j === i ? { ...q, [key]: value } : q));
    setForm({ ...form, requirements });
  };

  const submit = async (e) => {
    e.preventDefault();
    setError('');
    const body = {
      ...form,
      hours_per_week: Number(form.hours_per_week),
      slots: Number(form.slots),
      requirements: form.requirements.map((q) => ({ ...q, min_level: Number(q.min_level), weight: Number(q.weight) })),
    };
    try {
      if (role) await api.put(`/projects/${projectId}/roles/${role.id}`, body);
      else await api.post(`/projects/${projectId}/roles`, body);
      onSaved();
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  return (
    <form className="card form" onSubmit={submit} style={{ background: '#f8fafc' }}>
      <h3>{role ? 'Изменить роль' : 'Новая роль'}</h3>
      <ErrorBox error={error} />
      <div className="form-row">
        <label>Название роли
          <input required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="Frontend-разработчик" />
        </label>
        <label>Часов в неделю
          <input type="number" min={1} max={60} required value={form.hours_per_week} onChange={(e) => setForm({ ...form, hours_per_week: e.target.value })} />
        </label>
        <label>Мест
          <input type="number" min={1} max={10} required value={form.slots} onChange={(e) => setForm({ ...form, slots: e.target.value })} />
        </label>
      </div>
      <label>Описание
        <input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
      </label>
      <div>
        <p className="muted small" style={{ fontWeight: 600, marginBottom: 6 }}>ТРЕБУЕМЫЕ НАВЫКИ</p>
        <datalist id="skills-list">{skills.map((s) => <option key={s.id} value={s.name} />)}</datalist>
        <div className="stack">
          {form.requirements.map((q, i) => (
            <div key={i} className="form-row" style={{ alignItems: 'end' }}>
              <label>Навык
                <input list="skills-list" required value={q.skill} onChange={(e) => setReq(i, 'skill', e.target.value)} />
              </label>
              <label>Мин. уровень (1–5)
                <input type="number" min={1} max={5} required value={q.min_level} onChange={(e) => setReq(i, 'min_level', e.target.value)} />
              </label>
              <label>Вес (1–10)
                <input type="number" min={1} max={10} required value={q.weight} onChange={(e) => setReq(i, 'weight', e.target.value)} />
              </label>
              <button type="button" className="btn btn-danger btn-sm" disabled={form.requirements.length === 1}
                onClick={() => setForm({ ...form, requirements: form.requirements.filter((_, j) => j !== i) })}>Убрать</button>
            </div>
          ))}
        </div>
        <button type="button" className="btn btn-ghost mt" onClick={() => setForm({ ...form, requirements: [...form.requirements, { ...emptyReq }] })}>+ навык</button>
      </div>
      <div className="row">
        <button className="btn">Сохранить роль</button>
        <button type="button" className="btn btn-secondary" onClick={onCancel}>Отмена</button>
      </div>
    </form>
  );
}

export default RoleEditor;
