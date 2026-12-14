// Демо-аккаунты из сида (backend/internal/seed). Пароль одинаковый у всех.
export const DEMO_PASSWORD = 'demo12345';

export const DEMO_ACCOUNTS = [
  { email: 'aida@edumatch.local', role: 'student', icon: '🎓', title: 'Студент', who: 'Аида Сапарова', hint: 'Профиль с навыками, приглашения, peer review' },
  { email: 'author@edumatch.local', role: 'author', icon: '🚀', title: 'Автор проекта', who: 'Алексей Автор', hint: 'Подбор кандидатов и три варианта команды' },
  { email: 'admin@edumatch.local', role: 'admin', icon: '🛡️', title: 'Куратор', who: 'Администратор', hint: 'Подтверждение навыков, роли, журнал' },
];
