import { useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import AuthLayout from '../components/AuthLayout';
import DemoLogin from '../components/DemoLogin';
import { ErrorBox } from '../components/ui';

function Login() {
  const { login } = useAuth();
  const [form, setForm] = useState({ email: '', password: '' });
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (e) => {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      const res = await api.post('/auth/login', form);
      login(res.data);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthLayout>
        <h2>Добро пожаловать! 👋</h2>
        <p className="muted" style={{ marginBottom: 24 }}>Войдите в свой аккаунт</p>
        <form className="form" onSubmit={submit}>
          <ErrorBox error={error} />
          <label>Email
            <input type="email" placeholder="you@example.com" required value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          </label>
          <label>Пароль
            <input type="password" required value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          </label>
          <button className="btn" disabled={busy}>{busy ? '⏳ Входим…' : 'Войти →'}</button>
          <p className="muted">Нет аккаунта? <Link to="/register">Зарегистрироваться</Link></p>
        </form>
        <div className="divider"><span>или демо-вход в один клик</span></div>
        <DemoLogin compact />
    </AuthLayout>
  );
}

export default Login;
