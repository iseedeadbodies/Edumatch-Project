import { useCallback, useEffect, useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import InvitationList from '../components/InvitationList';
import { ErrorBox, Loader, SuccessBox } from '../components/ui';

const ACTION_TEXT = { accept: 'принято', decline: 'отклонено', cancel: 'отменено' };

function Invitations() {
  const { user } = useAuth();
  const [items, setItems] = useState(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const load = useCallback(() => api.get('/invitations/me').then((r) => setItems(r.data.invitations)).catch((e) => setError(errorMessage(e))), []);
  useEffect(() => { load(); }, [load]);

  const act = async (inv, action) => {
    setError(''); setNotice('');
    try {
      await api.post(`/invitations/${inv.id}/${action}`);
      setNotice(`«${inv.project_title}»: ${ACTION_TEXT[action]}`);
      load();
    } catch (e) { setError(errorMessage(e)); }
  };

  const invites = items?.filter((i) => i.kind === 'invite') || [];
  const applications = items?.filter((i) => i.kind === 'application') || [];

  return (
    <div className="container">
      <div className="page-head"><div><h1>Приглашения и отклики</h1>
        <p>{user.role === 'student' ? 'Отвечайте на приглашения здесь или кнопками в Telegram' : 'Приглашения в ваши проекты смотрите на странице проекта'}</p></div></div>
      <div className="stack">
        <ErrorBox error={error} />
        <SuccessBox text={notice} />
        {!items ? <Loader /> : (
          <>
            <h2>Меня пригласили</h2>
            <InvitationList items={invites} userId={user.id} onAction={act} showUser={false} />
            <h2 className="mt">Мои отклики</h2>
            <InvitationList items={applications} userId={user.id} onAction={act} showUser={false} />
          </>
        )}
      </div>
    </div>
  );
}

export default Invitations;
