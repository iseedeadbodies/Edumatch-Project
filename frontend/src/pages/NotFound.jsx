import { Link } from 'react-router-dom';

function NotFound() {
  return (
    <div className="container">
      <div className="card empty">
        <h1>404</h1>
        <p>Такой страницы нет.</p>
        <p className="mt"><Link to="/projects">К проектам</Link></p>
      </div>
    </div>
  );
}

export default NotFound;
