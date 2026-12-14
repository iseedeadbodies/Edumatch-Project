import { Component } from 'react';

// ErrorBoundary не даёт сайту превратиться в белый экран при ошибке на странице.
class ErrorBoundary extends Component {
  constructor(props) {
    super(props);
    this.state = { error: null };
  }

  static getDerivedStateFromError(error) {
    return { error };
  }

  componentDidCatch(error, info) {
    console.error('Ошибка интерфейса:', error, info);
  }

  reset = () => {
    localStorage.removeItem('token');
    window.location.href = '/login';
  };

  render() {
    if (!this.state.error) return this.props.children;
    return (
      <div className="container" style={{ maxWidth: 560 }}>
        <div className="card empty">
          <div style={{ fontSize: 48 }}>😕</div>
          <h2 style={{ margin: '12px 0 8px' }}>Не удалось показать страницу</h2>
          <p className="muted">Возможно, сервер ещё не обновлён или данные пришли в неожиданном формате.</p>
          <div className="row mt" style={{ justifyContent: 'center' }}>
            <button className="btn" onClick={() => window.location.reload()}>🔄 Обновить</button>
            <button className="btn btn-secondary" onClick={this.reset}>Выйти и войти заново</button>
          </div>
        </div>
      </div>
    );
  }
}

export default ErrorBoundary;
