import { useState } from 'react';
import { NavLink, Link } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { ROLE_LABELS } from '../lib/labels';
import { Avatar } from './ui';

function Navbar() {
  const { user, token, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);

  return (
    <nav className={`nav ${open ? 'open' : ''}`}>
      <div className="nav-inner">
        <Link to={token ? '/projects' : '/'} className="nav-logo" onClick={close}>
          <img src="/favicon.svg" alt="" width="30" height="30" style={{ borderRadius: 8, boxShadow: '0 0 0 2px rgba(255,255,255,.25)' }} />EduMatch
        </Link>
        {!token && (
          <div className="nav-guest">
            <NavLink to="/login">Войти</NavLink>
            <Link to="/register" className="btn btn-sm nav-cta">Регистрация</Link>
          </div>
        )}
        {token && (
          <>
            <button className="nav-burger" onClick={() => setOpen(!open)} aria-label="Меню">☰</button>
            <div className="nav-links" onClick={close}>
              <NavLink to="/projects">🚀 Проекты</NavLink>
              <NavLink to="/students">👥 Студенты</NavLink>
              <NavLink to="/invitations">📩 Приглашения</NavLink>
              <NavLink to="/notifications">🔔 Уведомления</NavLink>
              {user?.role === 'admin' && <NavLink to="/admin">🛡️ Кураторская</NavLink>}
            </div>
            <div className="nav-user">
              <Link to="/profile" onClick={close} className="row" style={{ color: '#fff', textDecoration: 'none' }}>
                <Avatar name={user?.full_name} />
                <span>
                  <div style={{ fontWeight: 600, lineHeight: 1.2 }}>{user?.full_name}</div>
                  <div style={{ fontSize: 12, opacity: 0.8 }}>{ROLE_LABELS[user?.role]}</div>
                </span>
              </Link>
              <button className="btn btn-sm btn-secondary" onClick={() => { close(); logout(); }}>Выйти</button>
            </div>
          </>
        )}
      </div>
    </nav>
  );
}

export default Navbar;
