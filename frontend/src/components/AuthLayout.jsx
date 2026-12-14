// AuthLayout — экран входа/регистрации: слева градиент с описанием, справа форма.
function AuthLayout({ children }) {
  return (
    <div className="auth-split">
      <div className="auth-side">
        <div className="auth-side-inner">
          <div style={{ fontSize: 64, marginBottom: 16 }}>🎓</div>
          <h1>EduMatch</h1>
          <p style={{ fontSize: 17, opacity: 0.9, marginTop: 12 }}>Умный подбор студенческих команд для проектов и хакатонов</p>
          <div className="features">
            <div>🎯 Рейтинг кандидатов с процентом совпадения</div>
            <div>👥 Три варианта состава команды за секунду</div>
            <div>✅ Навыки подтверждаются после peer review</div>
            <div>📲 Приглашения прямо в Telegram</div>
          </div>
        </div>
      </div>
      <div className="auth-form"><div>{children}</div></div>
    </div>
  );
}

export default AuthLayout;
