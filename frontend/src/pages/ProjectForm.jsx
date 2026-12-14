import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import api, { errorMessage, fieldErrors } from '../api/axios';
import { ErrorBox, FieldError, Loader } from '../components/ui';
import { toInputDate } from '../lib/labels';

// Создание и редактирование основной информации о проекте.
function ProjectForm() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [form, setForm] = useState({ title: '', description: '', status: 'recruiting', starts_on: '', deadline: '' });
  const [loading, setLoading] = useState(Boolean(id));
  const [error, setError] = useState('');
  const [fields, setFields] = useState({});
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  useEffect(() => {
    if (!id) return;
    api.get(`/projects/${id}`).then((r) => {
      const p = r.data;
      setForm({ title: p.title, description: p.description, status: p.status, starts_on: toInputDate(p.starts_on), deadline: toInputDate(p.deadline) });
    }).catch((e) => setError(errorMessage(e))).finally(() => setLoading(false));
  }, [id]);

  const submit = async (e) => {
    e.preventDefault();
    setError('');
    setFields({});
    try {
      const body = { ...form };
      if (id) delete body.status;
      const res = id ? await api.put(`/projects/${id}`, body) : await api.post('/projects', body);
      navigate(`/projects/${res.data.id}`);
    } catch (err) {
      setError(errorMessage(err));
      setFields(fieldErrors(err));
    }
  };

  if (loading) return <Loader />;

  return (
    <div className="container" style={{ maxWidth: 720 }}>
      <h1 style={{ marginBottom: 16 }}>{id ? 'Редактирование проекта' : 'Новый проект'}</h1>
      <form className="card form" onSubmit={submit}>
        <ErrorBox error={error} />
        <label>Название
          <input required minLength={3} value={form.title} onChange={set('title')} />
          <FieldError errors={fields} name="title" />
        </label>
        <label>Описание
          <textarea rows={5} value={form.description} onChange={set('description')} />
        </label>
        <div className="form-row">
          <label>Дата начала
            <input type="date" value={form.starts_on} onChange={set('starts_on')} />
          </label>
          <label>Дедлайн
            <input type="date" value={form.deadline} onChange={set('deadline')} />
            <FieldError errors={fields} name="deadline" />
          </label>
          {!id && (
            <label>Статус
              <select value={form.status} onChange={set('status')}>
                <option value="recruiting">Сразу открыть набор</option>
                <option value="draft">Черновик</option>
              </select>
            </label>
          )}
        </div>
        {!id && <p className="muted small">Роли и требования к навыкам добавляются на странице проекта после создания.</p>}
        <div className="row">
          <button className="btn">{id ? 'Сохранить' : 'Создать проект'}</button>
          <button type="button" className="btn btn-secondary" onClick={() => navigate(-1)}>Отмена</button>
        </div>
      </form>
    </div>
  );
}

export default ProjectForm;
