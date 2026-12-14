import { useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import { DEMO_ACCOUNTS, DEMO_PASSWORD } from '../lib/demo';
import { ErrorBox } from './ui';

// DemoLogin — вход в один клик под демо-аккаунтом нужной роли.
function DemoLogin({ compact = false }) {
  const { login } = useAuth();
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');

  const enter = async (email) => {
    setBusy(email);
    setError('');
    try {
      const res = await api.post('/auth/login', { email, password: DEMO_PASSWORD });
      login(res.data);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy('');
    }
  };

  return (
    <div>
      <div className={compact ? 'demo-list compact' : 'demo-list'}>
        {DEMO_ACCOUNTS.map((a) => (
          <button key={a.email} type="button" className="demo-btn" disabled={Boolean(busy)} onClick={() => enter(a.email)}>
            <span className="demo-icon">{a.icon}</span>
            <span className="demo-text">
              <strong>{busy === a.email ? 'Входим…' : a.title}</strong>
              {!compact && <span>{a.who} · {a.hint}</span>}
            </span>
            <span className="demo-arrow">→</span>
          </button>
        ))}
      </div>
      <div style={{ marginTop: 8 }}><ErrorBox error={error} /></div>
    </div>
  );
}

export default DemoLogin;
