import { Link } from 'react-router-dom';
import { formatDateTime } from '../lib/labels';

const INVITATION_STATUS = {
  pending: ['ожидает ответа', 'badge badge-warning'],
  accepted: ['принято', 'badge badge-success'],
  declined: ['отклонено', 'badge badge-danger'],
  cancelled: ['отменено', 'badge'],
};

// InvitationList — таблица приглашений/откликов с кнопками, доступными текущему пользователю.
function InvitationList({ items, userId, onAction, showProject = true, showUser = true }) {
  if (items.length === 0) return <div className="card empty">Пока ничего нет</div>;
  return (
    <div className="card table-wrap">
      <table>
        <thead><tr>{showProject && <th>Проект</th>}{showUser && <th>Студент</th>}<th>Роль</th><th>Тип</th><th>Статус</th><th>Дата</th><th></th></tr></thead>
        <tbody>{items.map((i) => {
          const [label, cls] = INVITATION_STATUS[i.status];
          const isStudent = i.user_id === userId;
          const actions = [];
          if (i.status === 'pending') {
            if (i.kind === 'invite' && isStudent) actions.push(['accept', 'Принять'], ['decline', 'Отказаться']);
            if (i.kind === 'invite' && !isStudent) actions.push(['cancel', 'Отменить']);
            if (i.kind === 'application' && !isStudent) actions.push(['accept', 'Принять в команду'], ['decline', 'Отклонить']);
            if (i.kind === 'application' && isStudent) actions.push(['cancel', 'Отозвать']);
          }
          return (
            <tr key={i.id}>
              {showProject && <td><Link to={`/projects/${i.project_id}`}>{i.project_title}</Link></td>}
              {showUser && <td><Link to={`/users/${i.user_id}`}>{i.user_name}</Link></td>}
              <td>{i.role_title}{i.message && <div className="muted small">«{i.message}»</div>}</td>
              <td>{i.kind === 'invite' ? 'приглашение' : 'отклик'}</td>
              <td><span className={cls}>{label}</span></td>
              <td className="small">{formatDateTime(i.created_at)}</td>
              <td><div className="row">{actions.map(([a, text]) => (
                <button key={a} className={a === 'accept' ? 'btn btn-sm' : 'btn btn-sm btn-secondary'} onClick={() => onAction(i, a)}>{text}</button>
              ))}</div></td>
            </tr>
          );
        })}</tbody>
      </table>
    </div>
  );
}

export default InvitationList;
