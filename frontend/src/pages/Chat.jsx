import { useEffect, useRef, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { useAuth } from '../auth/AuthContext';
import { ErrorBox } from '../components/ui';
import { formatDateTime } from '../lib/labels';

function wsUrl(projectId, token) {
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
  const base = import.meta.env.VITE_WS_URL || `${proto}://${window.location.host}`;
  return `${base}/ws/projects/${projectId}?token=${encodeURIComponent(token)}`;
}

function Chat() {
  const { id } = useParams();
  const { user, token } = useAuth();
  const [messages, setMessages] = useState([]);
  const [text, setText] = useState('');
  const [error, setError] = useState('');
  const [connected, setConnected] = useState(false);
  const ws = useRef(null);
  const bottom = useRef(null);

  useEffect(() => {
    api.get(`/projects/${id}/messages`).then((r) => setMessages(r.data.messages)).catch((e) => setError(errorMessage(e)));
    const socket = new WebSocket(wsUrl(id, token));
    socket.onopen = () => setConnected(true);
    socket.onclose = () => setConnected(false);
    socket.onmessage = (e) => setMessages((prev) => [...prev, JSON.parse(e.data)]);
    ws.current = socket;
    return () => socket.close();
  }, [id, token]);

  useEffect(() => { bottom.current?.scrollIntoView({ behavior: 'smooth' }); }, [messages]);

  const send = (e) => {
    e.preventDefault();
    if (!text.trim() || !connected) return;
    ws.current.send(JSON.stringify({ content: text.trim() }));
    setText('');
  };

  return (
    <div className="container" style={{ maxWidth: 800 }}>
      <div className="page-head">
        <h1>Чат команды</h1>
        <div className="row"><span className={connected ? 'badge badge-success' : 'badge'}>{connected ? 'онлайн' : 'нет соединения'}</span><Link to={`/projects/${id}`}>← к проекту</Link></div>
      </div>
      <ErrorBox error={error} />
      <div className="card" style={{ height: '60vh', overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: 10 }}>
        {messages.length === 0 && <div className="empty">Сообщений пока нет</div>}
        {messages.map((m) => {
          const mine = m.user_id === user.id;
          return (
            <div key={m.id} style={{ alignSelf: mine ? 'flex-end' : 'flex-start', maxWidth: '80%' }}>
              <div className="muted small">{mine ? 'Вы' : m.user_name} · {formatDateTime(m.created_at)}</div>
              <div style={{ background: mine ? '#ccfbf1' : '#f1f5f9', padding: '8px 12px', borderRadius: 12, whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>{m.content}</div>
            </div>
          );
        })}
        <div ref={bottom} />
      </div>
      <form className="row mt" onSubmit={send}>
        <input style={{ flex: 1 }} value={text} maxLength={2000} onChange={(e) => setText(e.target.value)} placeholder="Сообщение…" />
        <button className="btn" disabled={!connected}>Отправить</button>
      </form>
    </div>
  );
}

export default Chat;
