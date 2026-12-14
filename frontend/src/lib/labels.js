export const ROLE_LABELS = { student: 'Студент', author: 'Автор проекта', admin: 'Куратор' };

export const PROJECT_STATUS = {
  draft: { label: 'Черновик', cls: 'badge' },
  recruiting: { label: 'Набор команды', cls: 'badge badge-info' },
  in_progress: { label: 'В работе', cls: 'badge badge-warning' },
  completed: { label: 'Завершён', cls: 'badge badge-success' },
  cancelled: { label: 'Отменён', cls: 'badge badge-danger' },
};

// Разрешённые переходы статуса (дублируют машину состояний сервера только для кнопок).
export const STATUS_ACTIONS = {
  draft: [['recruiting', 'Открыть набор'], ['cancelled', 'Отменить']],
  recruiting: [['in_progress', 'Утвердить команду и начать'], ['draft', 'В черновик'], ['cancelled', 'Отменить']],
  in_progress: [['completed', 'Завершить проект'], ['cancelled', 'Отменить']],
  completed: [],
  cancelled: [],
};

export const EVIDENCE_LABELS = {
  '': 'без подтверждения',
  github: 'GitHub',
  portfolio: 'Портфолио',
  certificate: 'Сертификат',
  peer_review: 'Peer review',
};

export function formatDate(v) {
  if (!v) return '—';
  return new Date(v).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short', year: 'numeric' });
}

export function formatDateTime(v) {
  if (!v) return '—';
  return new Date(v).toLocaleString('ru-RU', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
}

export const toInputDate = (v) => (v ? String(v).slice(0, 10) : '');
