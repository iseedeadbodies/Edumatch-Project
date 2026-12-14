import { EVIDENCE_LABELS, PROJECT_STATUS } from '../lib/labels';

export function Loader({ text = 'Загрузка…' }) {
  return <div className="empty">{text}</div>;
}

export function ErrorBox({ error }) {
  if (!error) return null;
  return <div className="alert alert-error">{error}</div>;
}

export function SuccessBox({ text }) {
  if (!text) return null;
  return <div className="alert alert-success">{text}</div>;
}

export function StatusBadge({ status }) {
  const s = PROJECT_STATUS[status] || { label: status, cls: 'badge' };
  return <span className={s.cls}>{s.label}</span>;
}

export function SkillChip({ skill }) {
  const pending = !skill.verified && skill.evidence_type;
  return (
    <span className={`chip ${skill.verified ? 'verified' : ''}`}
      title={skill.verified ? `Подтверждён: ${EVIDENCE_LABELS[skill.evidence_type]}` : pending ? 'Подтверждение на проверке' : 'Не подтверждён'}>
      {skill.skill} · {skill.level}/5 {skill.verified ? '✔' : pending ? '⏳' : ''}
    </span>
  );
}

export function Progress({ value }) {
  return <div className="progress"><div style={{ width: `${Math.max(0, Math.min(100, value))}%` }} /></div>;
}

export function FieldError({ errors, name }) {
  return errors?.[name] ? <span className="field-error">{errors[name]}</span> : null;
}
