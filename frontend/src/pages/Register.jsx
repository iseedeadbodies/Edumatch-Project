import { useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage, fieldErrors } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import AuthLayout from '../components/AuthLayout';
import { ErrorBox, FieldError } from '../components/ui';

function Register() {
  const { login } = useAuth();
  const [form, setForm] = useState({ full_name: '', email: '', password: '', role: 'student' });
  const [error, setError] = useState('');
  const [fields, setFields] = useState({});
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  const submit = async (e) => {
    e.preventDefault();
    setBusy(true);
    setError('');
    setFields({});
    try {
      const res = await api.post('/auth/register', form);
      login(res.data);
    } catch (err) {
      setError(errorMessage(err));
      setFields(fieldErrors(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthLayout>
        <h2>Создать аккаунт ✨</h2>
        <p className="muted" style={{ marginBottom: 24 }}>Пара шагов — и можно искать команду</p>
        <form className="form" onSubmit={submit}>
          <ErrorBox error={error} />
          <label>Я —
            <select value={form.role} onChange={set('role')}>
              <option value="student">Студент: ищу проект и команду</option>
              <option value="author">Автор проекта: собираю команду</option>
            </select>
          </label>
          <label>Имя и фамилия
            <input required value={form.full_name} onChange={set('full_name')} />
            <FieldError errors={fields} name="full_name" />
          </label>
          <label>Email
            <input type="email" placeholder="you@example.com" required value={form.email} onChange={set('email')} />
            <FieldError errors={fields} name="email" />
          </label>
          <label>Пароль (не меньше 6 символов)
            <input type="password" required minLength={6} value={form.password} onChange={set('password')} />
            <FieldError errors={fields} name="password" />
          </label>
          <button className="btn" disabled={busy}>{busy ? '⏳ Создаём…' : 'Создать аккаунт →'}</button>
          <p className="muted">Уже есть аккаунт? <Link to="/login">Войти</Link></p>
        </form>
    </AuthLayout>
  );
}

export default Register;
