import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AuthProvider, useAuth } from './auth/AuthContext';
import ErrorBoundary from './components/ErrorBoundary';
import Navbar from './components/Navbar';
import { Loader } from './components/ui';
import Landing from './pages/Landing';
import Login from './pages/Login';
import Register from './pages/Register';
import Projects from './pages/Projects';
import ProjectForm from './pages/ProjectForm';
import ProjectDetail from './pages/ProjectDetail';
import Profile from './pages/Profile';
import UserProfile from './pages/UserProfile';
import Students from './pages/Students';
import Chat from './pages/Chat';
import Admin from './pages/Admin';
import Invitations from './pages/Invitations';
import Notifications from './pages/Notifications';
import NotFound from './pages/NotFound';

function Private({ children, roles }) {
  const { token, user, loading } = useAuth();
  if (!token) return <Navigate to="/login" replace />;
  if (loading || !user) return <Loader />;
  if (roles && !roles.includes(user.role)) return <Navigate to="/projects" replace />;
  return children;
}

function ServerBanner() {
  const { serverOutdated } = useAuth();
  if (!serverOutdated) return null;
  return <div className="server-banner">⚠️ Сервер ещё не обновлён до новой версии — вход и данные временно недоступны. Попробуйте позже.</div>;
}

function AppRoutes() {
  const { token } = useAuth();
  return (
    <Routes>
      <Route path="/" element={token ? <Navigate to="/projects" replace /> : <Landing />} />
      <Route path="/login" element={token ? <Navigate to="/projects" replace /> : <Login />} />
      <Route path="/register" element={token ? <Navigate to="/projects" replace /> : <Register />} />
      <Route path="/projects" element={<Private><Projects /></Private>} />
      <Route path="/projects/new" element={<Private roles={['author', 'admin']}><ProjectForm /></Private>} />
      <Route path="/projects/:id" element={<Private><ProjectDetail /></Private>} />
      <Route path="/projects/:id/edit" element={<Private roles={['author', 'admin']}><ProjectForm /></Private>} />
      <Route path="/projects/:id/chat" element={<Private><Chat /></Private>} />
      <Route path="/profile" element={<Private><Profile /></Private>} />
      <Route path="/users/:id" element={<Private><UserProfile /></Private>} />
      <Route path="/students" element={<Private><Students /></Private>} />
      <Route path="/invitations" element={<Private><Invitations /></Private>} />
      <Route path="/notifications" element={<Private><Notifications /></Private>} />
      <Route path="/admin" element={<Private roles={['admin']}><Admin /></Private>} />
      <Route path="*" element={<NotFound />} />
    </Routes>
  );
}

function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Navbar />
        <ServerBanner />
        <ErrorBoundary>
          <AppRoutes />
        </ErrorBoundary>
      </BrowserRouter>
    </AuthProvider>
  );
}

export default App;
