import { formatDateTime } from '../lib/labels';

const STATUS = {
  pending: ['в очереди', 'badge badge-info'],
  sent: ['доставлено', 'badge badge-success'],
  failed: ['ошибка', 'badge badge-danger'],
  skipped: ['пропущено', 'badge'],
};

const KINDS = {
  invitation: 'Приглашение', application: 'Отклик', invitation_answer: 'Ответ на приглашение',
  project_status: 'Статус проекта', deadline_reminder: 'Дедлайн', invitation_reminder: 'Напоминание о приглашении',
};

// Убираем HTML-разметку Telegram для показа на сайте.
const plain = (html) => html.replace(/<[^>]+>/g, '');

function NotificationTable({ items, onRetry, showUser }) {
  if (items.length === 0) return <div className="card empty">Уведомлений нет</div>;
  return (
    <div className="card table-wrap">
      <table>
        <thead><tr><th>Дата</th>{showUser && <th>Кому</th>}<th>Тип</th><th>Текст</th><th>Статус доставки</th><th>Попыток</th><th></th></tr></thead>
        <tbody>{items.map((n) => {
          const [label, cls] = STATUS[n.status];
          return (
            <tr key={n.id}>
              <td className="small">{formatDateTime(n.created_at)}</td>
              {showUser && <td>{n.user_name}</td>}
              <td>{KINDS[n.kind] || n.kind}</td>
              <td style={{ maxWidth: 360, whiteSpace: 'pre-wrap' }}>{plain(n.text)}</td>
              <td><span className={cls}>{label}</span>{n.last_error && <div className="muted small">{n.last_error}</div>}
                {n.status === 'pending' && n.attempts > 0 && <div className="muted small">повтор в {formatDateTime(n.next_attempt_at)}</div>}</td>
              <td>{n.attempts}</td>
              <td>{(n.status === 'failed' || n.status === 'skipped') && <button className="btn btn-secondary btn-sm" onClick={() => onRetry(n)}>Повторить</button>}</td>
            </tr>
          );
        })}</tbody>
      </table>
    </div>
  );
}

export default NotificationTable;
