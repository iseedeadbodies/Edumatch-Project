import { useCallback, useEffect, useState } from 'react';
import api, { errorMessage } from '../api/axios';
import { ErrorBox, Loader, SuccessBox } from './ui';
import { formatDate } from '../lib/labels';

function ReviewForm({ task, projectId, onDone, onError }) {
  const [score, setScore] = useState(5);
  const [comment, setComment] = useState('');
  const submit = async (e) => {
    e.preventDefault();
    try {
      const r = await api.post(`/projects/${projectId}/reviews`, { reviewee_id: task.reviewee_id, skill_id: task.skill_id, score: Number(score), comment });
      onDone(r.data.skill_confirmed
        ? `Оценка сохранена. Навык ${task.skill} у ${task.reviewee_name} теперь подтверждён (средняя ${r.data.average_score})`
        : `Оценка сохранена (средняя ${r.data.average_score} по ${r.data.reviews_count} оценкам)`);
    } catch (err) { onError(errorMessage(err)); }
  };
  return (
    <form className="row" onSubmit={submit} style={{ padding: '10px 0', borderBottom: '1px solid var(--border)' }}>
      <div style={{ flex: 1, minWidth: 180 }}><strong>{task.reviewee_name}</strong> <span className="muted small">({task.role_title})</span> — {task.skill}</div>
      <select value={score} onChange={(e) => setScore(e.target.value)} style={{ width: 80 }}>{[5, 4, 3, 2, 1].map((s) => <option key={s}>{s}</option>)}</select>
      <input placeholder="Комментарий" value={comment} onChange={(e) => setComment(e.target.value)} style={{ width: 220 }} />
      <button className="btn btn-sm">Оценить</button>
    </form>
  );
}

// ReviewsTab — peer review после завершения проекта.
function ReviewsTab({ project }) {
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const load = useCallback(() => api.get(`/projects/${project.id}/reviews`).then((r) => setData(r.data)).catch((e) => setError(errorMessage(e))), [project.id]);
  useEffect(() => { load(); }, [load]);

  if (!data) return error ? <ErrorBox error={error} /> : <Loader />;

  return (
    <div className="stack">
      <ErrorBox error={error} />
      <SuccessBox text={notice} />
      {project.status !== 'completed' && <div className="alert alert-info">Peer review откроется после завершения проекта.</div>}
      {data.can_review && (
        <div className="card">
          <h2>⭐ Оцените участников</h2>
          <p className="muted small">Оцените навыки, которые требовались на роли участника. Себя и чужие команды оценить нельзя, повторно — тоже. Высокие оценки подтверждают навык в профиле.</p>
          {data.pending.length === 0 ? <p className="muted mt">Вы оценили всех — спасибо!</p>
            : data.pending.map((t) => <ReviewForm key={`${t.reviewee_id}-${t.skill_id}`} task={t} projectId={project.id}
              onDone={(m) => { setNotice(m); setError(''); load(); }} onError={(m) => { setError(m); setNotice(''); }} />)}
        </div>
      )}
      <div className="card">
        <h2>📊 Оценки команды</h2>
        {data.reviews.length === 0 ? <p className="muted">Оценок пока нет</p> : (
          <div className="table-wrap"><table>
            <thead><tr><th>Кто</th><th>Кого</th><th>Навык</th><th>Оценка</th><th>Комментарий</th><th>Дата</th></tr></thead>
            <tbody>{data.reviews.map((r) => (
              <tr key={r.id}><td>{r.reviewer_name}</td><td>{r.reviewee_name}</td><td>{r.skill}</td><td>{'★'.repeat(r.score)}</td><td>{r.comment}</td><td className="small">{formatDate(r.created_at)}</td></tr>
            ))}</tbody>
          </table></div>
        )}
      </div>
    </div>
  );
}

export default ReviewsTab;
