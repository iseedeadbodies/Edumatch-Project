import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import api, { errorMessage } from '../api/axios';
import { Avatar, ErrorBox, Loader, Progress, SuccessBox } from './ui';

const REASON_COLORS = { match: 'var(--success)', partial: 'var(--warning)', missing: 'var(--danger)', penalty: 'var(--warning)', info: 'var(--muted)' };

function Reasons({ reasons }) {
  return (
    <ul style={{ listStyle: 'none', marginTop: 6 }} className="small">
      {reasons.map((r, i) => <li key={i} style={{ color: REASON_COLORS[r.kind] }}>• {r.text}</li>)}
    </ul>
  );
}

function CandidateRow({ c, role, onInvite }) {
  const [open, setOpen] = useState(false);
  return (
    <div style={{ padding: '10px 0', borderBottom: '1px solid var(--border)' }}>
      <div className="spread">
        <div style={{ flex: 1, minWidth: 180 }}>
          <Link to={`/users/${c.user_id}`} className="row" style={{ display: 'inline-flex' }}><Avatar name={c.name} size="sm" /><strong>{c.name}</strong></Link>
          <span className="muted small"> · подтверждено навыков: {c.verified_skills}{c.missing_skills ? ` · нет навыков: ${c.missing_skills}` : ''}</span>
          <div className="row" style={{ marginTop: 4 }}>
            <div style={{ width: 160 }}><Progress value={c.percent} /></div>
            <strong>{c.percent}%</strong>
            <button className="btn btn-ghost btn-sm" onClick={() => setOpen(!open)}>{open ? 'скрыть причины' : 'почему?'}</button>
          </div>
        </div>
        {c.invitation_status
          ? <span className="badge badge-warning">приглашён: {c.invitation_role}</span>
          : <button className="btn btn-sm" onClick={() => onInvite(c, role)}>📩 Пригласить</button>}
      </div>
      {open && <Reasons reasons={c.reasons} />}
    </div>
  );
}

// MatchingTab — рейтинг кандидатов по ролям и три варианта состава команды.
function MatchingTab({ project, reload }) {
  const [roles, setRoles] = useState(null);
  const [variants, setVariants] = useState(null);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const load = useCallback(() => {
    Promise.all([api.get(`/projects/${project.id}/candidates`), api.get(`/projects/${project.id}/team-variants`)])
      .then(([c, v]) => { setRoles(c.data.roles); setVariants(v.data); })
      .catch((e) => setError(errorMessage(e)));
  }, [project.id]);

  useEffect(() => { load(); }, [load]);

  const invite = async (c, role) => {
    setError(''); setNotice('');
    try {
      await api.post(`/projects/${project.id}/invitations`, { user_id: c.user_id, role_id: role.id });
      setNotice(`${c.name} приглашён(а) на роль «${role.title}»`);
      load(); reload();
    } catch (e) { setError(errorMessage(e)); }
  };

  const inviteVariant = async (v) => {
    setError(''); setNotice('');
    const errors = [];
    let sent = 0;
    for (const a of v.assignments) {
      try { await api.post(`/projects/${project.id}/invitations`, { user_id: a.user_id, role_id: a.role_id }); sent += 1; } catch (e) { errors.push(`${a.name}: ${errorMessage(e)}`); }
    }
    if (sent) setNotice(`Отправлено приглашений: ${sent}`);
    if (errors.length) setError(errors.join('; '));
    load(); reload();
  };

  if (project.status !== 'recruiting') return <div className="card empty">Подбор доступен, пока идёт набор команды</div>;
  if (!roles && !error) return <Loader text="Считаем совпадения…" />;

  return (
    <div className="stack">
      <ErrorBox error={error} />
      <SuccessBox text={notice} />
      {variants && (
        <div className="card">
          <h2>🧠 Варианты состава команды</h2>
          <p className="muted small">Собраны из лучших кандидатов, один студент занимает одно место. Подтверждённые навыки весят больше.</p>
          {variants.notes.map((n) => <div key={n} className="alert alert-info mt">{n}</div>)}
          <div className="grid mt">
            {variants.variants.map((v) => (
              <div key={v.title} className="card" style={{ background: '#f8fafc' }}>
                <div className="spread"><h3>{v.title}</h3><span className="badge badge-primary">ср. {v.avg_percent}%</span></div>
                <table className="small"><tbody>
                  {v.assignments.map((a) => <tr key={a.role_id + a.user_id}><td>{a.role_title}</td><td><Link to={`/users/${a.user_id}`}>{a.name}</Link></td><td>{a.percent}%</td></tr>)}
                </tbody></table>
                {v.unfilled.map((u) => <div key={u.role_id} className="alert alert-error small mt">{u.message}</div>)}
                {v.assignments.length > 0 && <button className="btn btn-sm mt" onClick={() => inviteVariant(v)}>📩 Пригласить этот состав</button>}
              </div>
            ))}
          </div>
        </div>
      )}
      {roles?.map(({ role, candidates }) => (
        <div key={role.id} className="card">
          <div className="spread">
            <h3>🎯 {role.title}</h3>
            <span className="muted small">{(role.requirements || []).map((q) => `${q.skill} ≥${q.min_level} (вес ${q.weight})`).join(', ')} · {role.hours_per_week} ч/нед · свободно {role.slots - role.filled}</span>
          </div>
          {role.filled >= role.slots ? <p className="muted">Все места заняты</p>
            : candidates.length === 0 ? <p className="muted">Подходящих студентов нет</p>
              : candidates.map((c) => <CandidateRow key={c.user_id} c={c} role={role} onInvite={invite} />)}
        </div>
      ))}
    </div>
  );
}

export default MatchingTab;
