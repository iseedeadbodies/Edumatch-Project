import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import ProfileView from '../components/ProfileView';
import { ErrorBox, Loader } from '../components/ui';

function UserProfile() {
  const { id } = useParams();
  const [user, setUser] = useState(null);
  const [error, setError] = useState('');

  useEffect(() => {
    api.get(`/users/${id}`).then((r) => setUser(r.data)).catch((e) => setError(errorMessage(e)));
  }, [id]);

  return (
    <div className="container" style={{ maxWidth: 860 }}>
      <ErrorBox error={error} />
      {!user && !error && <Loader />}
      {user && <ProfileView user={user} />}
    </div>
  );
}

export default UserProfile;
