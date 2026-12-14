import { Link } from 'react-router-dom';
import DemoLogin from '../components/DemoLogin';

const STEPS = [
  ['🛠️', 'Студент заполняет профиль', 'Навыки с уровнем 1–5 и доказательствами: GitHub, портфолио, сертификат.'],
  ['🧩', 'Автор описывает роли', 'Для каждой роли — нужные навыки, минимальный уровень, вес и часы в неделю.'],
  ['🎯', 'EduMatch подбирает команду', 'Рейтинг кандидатов с процентом совпадения и три варианта состава без повторов.'],
  ['⭐', 'После проекта — peer review', 'Участники оценивают друг друга, и подтверждённые навыки поднимают рейтинг.'],
];

const FEATURES = [
  ['📊', 'Процент совпадения', 'Не просто список — видно, почему кандидат подходит и чего ему не хватает.'],
  ['✅', 'Подтверждённые навыки', 'Навык с доказательством весит больше, чем просто заявленный.'],
  ['👥', 'Три варианта команды', 'Сравнивайте составы и приглашайте весь вариант одной кнопкой.'],
  ['📲', 'Telegram-бот', 'Приглашения с кнопками «Принять / Отклонить» и напоминания о дедлайнах.'],
  ['💬', 'Чат команды', 'Обсуждение проекта в реальном времени прямо на сайте.'],
  ['🛡️', 'Кураторская', 'Куратор подтверждает навыки, управляет ролями и видит журнал уведомлений.'],
];

const DEMO_CANDIDATES = [
  ['АС', 'Аида Сапарова', 97, 'React 5 ✓ · JavaScript 4 ✓ · CSS 4 ✓'],
  ['ДК', 'Дана Ким', 58, 'React 3 · JavaScript 3 ✓'],
  ['КА', 'Камила Ахметова', 34, 'CSS 4 ✓ · нет JavaScript'],
];

function Landing() {
  return (
    <div className="landing">
      <section className="landing-hero">
        <div className="landing-hero-inner">
          <div className="fade-up">
            <span className="pill">🎓 Платформа для студенческих проектов</span>
            <h1>Соберите команду мечты <span className="gradient-text">за минуту</span></h1>
            <p className="lead">EduMatch сравнивает навыки студентов с ролями проекта, показывает процент совпадения и предлагает три готовых состава команды.</p>
            <div className="row" style={{ gap: 12, marginTop: 28 }}>
              <a href="#demo" className="btn btn-lg">⚡ Попробовать демо</a>
              <Link to="/register" className="btn btn-lg btn-glass">Создать аккаунт</Link>
            </div>
            <div className="hero-stats">
              <div><strong>3</strong><span>варианта команды</span></div>
              <div><strong>1–5</strong><span>уровни навыков</span></div>
              <div><strong>24/7</strong><span>уведомления в Telegram</span></div>
            </div>
          </div>
          <div className="mock fade-up delay-1" aria-hidden="true">
            <div className="mock-head"><span>🎯 Frontend-разработчик</span><span className="mock-tag">React ≥4 · JS ≥3</span></div>
            {DEMO_CANDIDATES.map(([ini, name, pct, why]) => (
              <div key={name} className="mock-row">
                <span className="avatar avatar-sm">{ini}</span>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div className="spread"><strong>{name}</strong><strong className="mock-pct">{pct}%</strong></div>
                  <div className="mock-bar"><div style={{ width: `${pct}%` }} /></div>
                  <div className="mock-why">{why}</div>
                </div>
              </div>
            ))}
            <div className="mock-foot">👥 Вариант 1 · средний балл 94%</div>
          </div>
        </div>
      </section>

      <section className="landing-section">
        <h2 className="section-title">Как это работает</h2>
        <div className="steps">
          {STEPS.map(([icon, title, text], i) => (
            <div key={title} className="step">
              <div className="step-num">{i + 1}</div>
              <div className="step-icon">{icon}</div>
              <h3>{title}</h3>
              <p>{text}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="landing-section">
        <h2 className="section-title">Возможности</h2>
        <div className="features-grid">
          {FEATURES.map(([icon, title, text]) => (
            <div key={title} className="feature">
              <div className="feature-icon">{icon}</div>
              <h3>{title}</h3>
              <p>{text}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="landing-section" id="demo">
        <div className="demo-card">
          <div>
            <h2>Посмотрите изнутри — без регистрации</h2>
            <p>Выберите роль, и вы сразу окажетесь в демо-аккаунте с заполненными проектами, навыками и командами.</p>
          </div>
          <DemoLogin />
        </div>
      </section>

      <footer className="footer">
        <span>🎓 EduMatch · умный подбор студенческих команд</span>
        <span><Link to="/login">Вход</Link> · <Link to="/register">Регистрация</Link> · <a href="https://github.com/iseedeadbodies/Edumatch-Project" target="_blank" rel="noreferrer">GitHub</a></span>
      </footer>
    </div>
  );
}

export default Landing;
