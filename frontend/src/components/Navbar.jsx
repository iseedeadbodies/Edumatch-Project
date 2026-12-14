import { useState } from 'react';
import { NavLink, Link } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { ROLE_LABELS } from '../lib/labels';

function Navbar() {
  const { user, token, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);

  return (
    <nav className={`nav ${open ? 'open' : ''}`}>
      <div className="nav-inner">
        <Link to="/projects" className="nav-logo" onClick={close}>EduMatch</Link>
        {token && (
          <>
            <button className="nav-burger" onClick={() => setOpen(!open)} aria-label="Меню">☰</button>
            <div className="nav-links" onClick={close}>
              <NavLink to="/projects">Проекты</NavLink>
              <NavLink to="/students">Студенты</NavLink>
              <NavLink to="/invitations">Приглашения</NavLink>
              <NavLink to="/notifications">Уведомления</NavLink>
              <NavLink to="/profile">Профиль</NavLink>
              {user?.role === 'admin' && <NavLink to="/admin">Кураторская</NavLink>}
            </div>
            <div className="nav-user">
              <span>{user?.full_name} <span className="badge">{ROLE_LABELS[user?.role]}</span></span>
              <button className="btn btn-sm btn-secondary" onClick={() => { close(); logout(); }}>Выйти</button>
            </div>
          </>
        )}
      </div>
    </nav>
  );
}

export default Navbar;
