import { EVIDENCE_LABELS, ROLE_LABELS } from '../lib/labels';
import { Avatar, SkillChip } from './ui';

// Публичная часть профиля: о себе, навыки, портфолио.
function ProfileView({ user }) {
  return (
    <div className="stack">
      <div className="card">
        <div className="row" style={{ gap: 16 }}>
          <Avatar name={user.full_name} size="lg" />
          <div>
            <h1 style={{ fontSize: 24 }}>{user.full_name}</h1>
            <span className="badge badge-primary">{ROLE_LABELS[user.role]}</span>
          </div>
        </div>
        <p className="muted">{[user.university, user.course ? `${user.course} курс` : '', user.hours_per_week ? `готов(а) уделять ${user.hours_per_week} ч/нед` : ''].filter(Boolean).join(' · ')}</p>
        {user.about_me && <p className="mt" style={{ whiteSpace: 'pre-wrap' }}>{user.about_me}</p>}
        <div className="row mt">
          {user.github_url && <a href={user.github_url} target="_blank" rel="noreferrer">🐙 GitHub</a>}
          {user.portfolio_url && <a href={user.portfolio_url} target="_blank" rel="noreferrer">🌐 Сайт-портфолио</a>}
        </div>
      </div>
      {user.role === 'student' && (
        <>
          <div className="card">
            <h2>🛠️ Навыки</h2>
            {(user.skills || []).length === 0 && <p className="muted">Навыки не указаны</p>}
            <div className="table-wrap">
              <table>
                <tbody>{(user.skills || []).map((s) => (
                  <tr key={s.skill_id}>
                    <td><SkillChip skill={s} /></td>
                    <td>{s.verified
                      ? <span className="badge badge-success">подтверждён: {EVIDENCE_LABELS[s.evidence_type]}</span>
                      : s.evidence_type ? <span className="badge badge-warning">на проверке: {EVIDENCE_LABELS[s.evidence_type]}</span>
                        : <span className="badge">не подтверждён</span>}</td>
                    <td>{s.evidence_url && <a href={s.evidence_url} target="_blank" rel="noreferrer">доказательство</a>}</td>
                  </tr>
                ))}</tbody>
              </table>
            </div>
          </div>
          <div className="card">
            <h2>💼 Портфолио</h2>
            {(user.portfolio || []).length === 0 && <p className="muted">Работ пока нет</p>}
            <div className="stack">{(user.portfolio || []).map((p) => (
              <div key={p.id}>
                <strong>{p.url ? <a href={p.url} target="_blank" rel="noreferrer">{p.title}</a> : p.title}</strong>
                {p.description && <p className="muted">{p.description}</p>}
              </div>
            ))}</div>
          </div>
        </>
      )}
    </div>
  );
}

export default ProfileView;
