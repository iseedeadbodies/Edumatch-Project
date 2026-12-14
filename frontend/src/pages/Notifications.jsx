import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import NotificationTable from '../components/NotificationTable';
import { ErrorBox, Loader, SuccessBox } from '../components/ui';

function Notifications() {
  const { user } = useAuth();
  const [items, setItems] = useState(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const load = useCallback(() => api.get('/notifications/me').then((r) => setItems(r.data.notifications)).catch((e) => setError(errorMessage(e))), []);
  useEffect(() => { load(); const t = setInterval(load, 10000); return () => clearInterval(t); }, [load]);

  const retry = async (n) => {
    try { await api.post(`/notifications/${n.id}/retry`); setNotice('Уведомление поставлено в очередь'); setError(''); load(); } catch (e) { setError(errorMessage(e)); }
  };

  return (
    <div className="container">
      <div className="page-head"><div><h1>Журнал уведомлений</h1><p>Что и когда отправлялось вам в Telegram, со статусом доставки</p></div></div>
      {!user.telegram_linked && <div className="alert alert-info" style={{ marginBottom: 12 }}>Telegram не привязан — уведомления помечаются как пропущенные. <Link to="/profile">Привязать в профиле</Link></div>}
      <div className="stack">
        <ErrorBox error={error} />
        <SuccessBox text={notice} />
        {items ? <NotificationTable items={items} onRetry={retry} /> : <Loader />}
      </div>
    </div>
  );
}

export default Notifications;
