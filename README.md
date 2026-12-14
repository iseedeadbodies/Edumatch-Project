# EduMatch — умный подбор студенческих команд

EduMatch помогает авторам проектов собирать команды из студентов. Студенты указывают навыки с уровнем 1–5 и подтверждают их (GitHub, портфолио, сертификат или peer review). Авторы описывают роли с требуемыми навыками. Система ранжирует кандидатов на каждую роль, предлагает три варианта состава команды и рассылает приглашения в Telegram с кнопками «Принять / Отказаться».

## Возможности

**Базовый функционал (MVP)**
- регистрация и вход (JWT), роли: **студент**, **автор проекта**, **куратор (admin)**;
- профиль студента: вуз, курс, свободные часы в неделю, навыки с уровнями и подтверждением, портфолио;
- проекты: описание, роли, сроки, статус; создание, просмотр, редактирование и удаление (CRUD); поиск и фильтры по тексту, статусу, навыку и «мои проекты»; пагинация;
- поиск студентов по имени или вузу, навыку, минимальному уровню и подтверждённости;
- проверка входных данных на сервере и понятные сообщения об ошибках на русском, с указанием полей;
- адаптивный интерфейс: на телефоне меню сворачивается в «бургер», сетки складываются в одну колонку.

**Модуль «Умный подбор и сборка команд»**
- навык студента: уровень 1–5 и подтверждение (GitHub, портфолио, сертификат — проверяет куратор; peer review — выставляется автоматически);
- роль проекта: требуемые навыки, минимальный уровень, вес, часы в неделю и число мест;
- рейтинг кандидатов на роль: процент совпадения и список причин оценки;
- подтверждённый навык даёт больший результат, чем неподтверждённый (множитель `MATCH_UNVERIFIED_FACTOR`);
- 3 варианта состава команды без повторяющихся студентов; если роль закрыть некем, выводится сообщение;
- приглашения (автор → студент) и отклики (студент → автор), утверждение состава (переход проекта в статус «в работе»);
- peer review после завершения проекта: нельзя оценить себя, чужую команду и один навык дважды;
- по итогам peer review навык подтверждается, и оценка студента при следующем подборе растёт.

**Модуль «Telegram-бот приглашений и уведомлений»**
- привязка Telegram к профилю через одноразовую ссылку `https://t.me/<бот>?start=<токен>` с ограниченным сроком действия;
- приглашение приходит в Telegram с кнопками «Принять / Отказаться», ответ меняет статус на сайте;
- автор получает уведомление об ответе студента;
- команды бота: `/projects`, `/invites`, `/on`, `/off`, `/help`;
- напоминания по расписанию: близкий дедлайн проекта и приглашения без ответа (без повторов);
- журнал уведомлений со статусом доставки (в очереди, доставлено, ошибка, пропущено), автоматический повтор с экспоненциальной задержкой и ручной повтор.

## Стек

| Часть | Технологии |
|---|---|
| Бэкенд | Go 1.25+, Gin, pgx (PostgreSQL), JWT, bcrypt, WebSocket (чат команды) |
| База данных | PostgreSQL 14+, SQL-миграции в `backend/migrations` |
| Фронтенд | React 19, React Router, Axios, Vite |
| Бот | Telegram Bot API (long polling, без сторонних библиотек) |
| Развёртывание | Linux VPS, systemd, nginx |

## Архитектура

```
backend/
  cmd/server        точка входа: сборка зависимостей и маршрутов
  cmd/seed          заполнение базы демо-данными
  migrations        SQL-миграции (встраиваются в бинарник и применяются при старте)
  internal/
    config          все настройки из переменных окружения, без «магических чисел» в коде
    handlers        HTTP-слой: разбор запроса → вызов сервиса → JSON
    middleware      JWT, проверка ролей, CORS, проверка UUID в пути
    services        бизнес-логика; зависит от интерфейсов хранилищ (Dependency Inversion)
    domain          чистые правила: машины состояний проекта и приглашения, правила peer review
    matching        алгоритм подбора и сборки вариантов команды (без БД)
    repositories    работа с PostgreSQL (только SQL)
    telegram        клиент Bot API и обработчик команд и кнопок бота
    apperr, httpx   единый формат ошибок и помощники HTTP-слоя
frontend/src
  pages, components, auth (контекст авторизации), api (axios-клиент), lib
deploy/             systemd-сервис, конфиг nginx, скрипт обновления
```

Как связаны части: `handler → service → repository`. Сервисы получают зависимости через конструкторы в `main.go` и зависят от интерфейсов, поэтому их можно тестировать с подменой хранилищ (см. `services/dispatcher_test.go`, `telegram/bot_test.go`). Сервисы подписываются на события друг друга (`ProjectService.Subscribe`, `InvitationService.SetNotifier`): при закрытии набора отменяются приглашения, а Telegram получает уведомления. Бизнес-сервисы при этом не знают о Telegram.

### Алгоритм подбора (`internal/matching`)

Для каждого требуемого навыка роли:

```
вклад = доля веса навыка × (уровень / 5) × множители
множители: ×0.7 — навык не подтверждён; ×0.5 — уровень ниже минимального
```

Совпадение равно сумме вкладов в процентах. Если студент указал меньше свободных часов, чем нужно роли, результат умножается ещё на 0.8. Каждое слагаемое попадает в список причин, например: «Go: уровень 4/5, подтверждён (GitHub) — +36.0 из 60%».

Варианты команды собираются перебором лучших кандидатов каждой роли (по умолчанию топ-5 на место). Студент может занять только одно место. Сочетания сортируются по сумме процентов, и берутся три различных. Если на роль никого не нашлось, место остаётся пустым и выводится сообщение «Роль … не закрыта». Все коэффициенты задаются в `.env`.

### Машины состояний

- **Проект:** `draft → recruiting → in_progress → completed`, а из любого незавершённого статуса — в `cancelled`. Переход `recruiting → in_progress` — это утверждение состава; для него в команде должен быть хотя бы один участник.
- **Приглашение:** `pending → accepted | declined | cancelled`. На приглашение отвечает студент, а отменяет его автор. На отклик отвечает автор, а отзывает его студент. Если переход запрещён, сервер возвращает 403 или 422 с объяснением.
- Принятие выполняется в транзакции с блокировкой строки роли (`SELECT … FOR UPDATE`), поэтому одно место не займут дважды. Повторную оценку в peer review блокирует уникальный ключ `(project, reviewer, reviewee, skill)`.

## Установка и запуск (локально)

Нужны Go 1.25+, Node.js 20+ и PostgreSQL 14+.

```bash
git clone https://github.com/iseedeadbodies/Edumatch-Project.git
cd Edumatch-Project

# 1. база данных
createdb edumatch            # или: sudo -u postgres createdb -O $USER edumatch

# 2. бэкенд
cd backend
cp .env.example .env         # впишите DATABASE_URL и JWT_SECRET (openssl rand -hex 32)
go run ./cmd/seed            # миграции + демо-данные
go run ./cmd/server          # API на http://localhost:8080

# 3. фронтенд (в другом терминале)
cd frontend
cp .env.example .env
npm install
npm run dev                  # http://localhost:5173, /api проксируется на :8080
```

Тесты запускаются одной командой из корня: `make test` (или `cd backend && go test ./...`, или `npm test` в `frontend`). Сейчас в проекте 39 модульных тестов: алгоритм подбора, сборка вариантов, машины состояний проекта и приглашения, правила peer review, доставка уведомлений с повторами, команды и кнопки Telegram-бота, конфиг.

## Переменные окружения

Все переменные перечислены в `backend/.env.example`. Секреты хранятся только в `.env`, который не попадает в git.

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `DATABASE_URL` | — (обязательна) | строка подключения к PostgreSQL |
| `JWT_SECRET` | — (обязательна) | ключ подписи токенов |
| `JWT_TTL_HOURS` | 24 | срок жизни токена |
| `PORT` | 8080 | порт API |
| `ALLOWED_ORIGINS` | http://localhost:5173 | адреса фронтенда для CORS, через запятую (старое имя `ALLOWED_ORIGIN` тоже понимается) |
| `PUBLIC_URL` | первый адрес из `ALLOWED_ORIGINS` | адрес сайта для ссылок в сообщениях бота |
| `MIGRATE_ON_START` | true | применять миграции при старте; таблицы первой версии проекта (без `schema_migrations`) при этом переносятся в схему `legacy` |
| `SEED_ON_EMPTY` | true | если в базе нет пользователей, заполнить её демо-данными при старте |
| `PROJECTS_PAGE_SIZE`, `USERS_LIST_LIMIT`, `CHAT_HISTORY_LIMIT`, `CHAT_MAX_LENGTH` | 12, 100, 200, 2000 | лимиты |
| `MATCH_UNVERIFIED_FACTOR` | 0.7 | множитель неподтверждённого навыка |
| `MATCH_BELOW_MIN_PENALTY` | 0.5 | множитель за уровень ниже минимального |
| `MATCH_HOURS_PENALTY` | 0.8 | множитель за нехватку часов |
| `MATCH_MIN_TEAM_PERCENT` | 30 | порог попадания кандидата в вариант команды |
| `MATCH_TEAM_VARIANTS` | 3 | число вариантов команды |
| `MATCH_CANDIDATES_LIMIT` | 20 | длина рейтинга кандидатов |
| `REVIEW_CONFIRM_MIN_SCORE`, `REVIEW_CONFIRM_MIN_COUNT` | 4, 1 | при какой средней оценке и каком числе оценок навык подтверждается |
| `TELEGRAM_BOT_TOKEN` | пусто | токен от @BotFather; если пусто, бот выключен |
| `TELEGRAM_BOT_USERNAME` | пусто | имя бота без @ (для ссылки привязки) |
| `TELEGRAM_LINK_TTL_MINUTES` | 15 | срок действия ссылки привязки |
| `NOTIFY_DISPATCH_INTERVAL_SECONDS` | 10 | как часто отправлять уведомления из журнала |
| `NOTIFY_MAX_ATTEMPTS`, `NOTIFY_RETRY_BASE_SECONDS` | 5, 30 | повторы доставки: 30 с, 1 мин, 2 мин… |
| `REMINDER_INTERVAL_MINUTES` | 60 | период проверки напоминаний |
| `REMINDER_DEADLINE_BEFORE_HOURS` | 72 | за сколько часов напоминать о дедлайне |
| `REMINDER_INVITE_AFTER_HOURS` | 24 | через сколько часов напоминать о приглашении без ответа |
| `SEED_PASSWORD` | demo12345 | пароль демо-пользователей |

Фронтенд: `VITE_API_URL` (по умолчанию `/api/v1`) и `VITE_WS_URL` (по умолчанию тот же хост).

## Демо-данные и сценарий

Сервер сам заполняет пустую базу демо-данными (`SEED_ON_EMPTY`), вручную — `go run ./cmd/seed`. У всех пользователей пароль `demo12345`; на главной странице и на странице входа есть кнопки демо-входа в один клик за студента, автора и куратора.

| Email | Роль |
|---|---|
| admin@edumatch.local | куратор |
| author@edumatch.local, author2@edumatch.local | авторы проектов |
| aida@, bekzat@, dana@, ernar@, zhanna@, ilyas@, kamila@, nurlan@, olga@ (…@edumatch.local) | студенты |

**Сквозной сценарий**

1. Войдите как `author@`, нажмите «+ Новый проект» и добавьте роли с навыками. Можно взять готовый проект «Платформа учёта посещаемости».
2. Откройте вкладку **«Подбор команды»**: там рейтинг кандидатов с процентами и кнопкой «почему?», а также 3 варианта состава.
3. Пригласите студентов (по одному или кнопкой «Пригласить этот состав»).
4. Студент (например, `aida@`) открывает «Профиль → Привязать Telegram», переходит по ссылке и нажимает Start. Приглашение приходит в Telegram, студент принимает его кнопкой. Статус на сайте меняется, автору приходит уведомление.
5. Автор нажимает «Утвердить команду и начать», затем «Завершить проект».
6. Участники открывают вкладку **«Peer review»** и оценивают навыки друг друга.
7. В профиле студента навык становится подтверждённым (peer review), а при новом подборе процент совпадения растёт.

Для шагов 6–7 есть готовый завершённый проект «Сайт студенческого клуба». Войдите как `ilyas@` и поставьте 5 по React студентке Камиле. Её совпадение с ролью Frontend в проекте «Платформа учёта посещаемости» вырастет с 29.2% до 33.7%. Проверить можно вкладкой «Подбор команды» у `author@` до и после оценки.

## API

Базовый адрес: `/api/v1`. Все маршруты, кроме регистрации и входа, требуют заголовок `Authorization: Bearer <token>`. Ошибки приходят в виде `{"error": "текст", "code": "...", "fields": {...}}`.

| Метод | Путь | Кто | Описание |
|---|---|---|---|
| POST | /auth/register | все | регистрация `{email, password, full_name, role: student\|author}` |
| POST | /auth/login | все | вход, возвращает `{token, user}` |
| GET / PUT | /users/me | любой | мой профиль / изменить профиль |
| PUT | /users/me/notifications | любой | `{enabled}` — включить или выключить уведомления |
| PUT | /users/me/skills | студент | добавить или изменить навык `{skill, level, evidence_type, evidence_url}` |
| DELETE | /users/me/skills/:skillId | студент | удалить навык |
| POST / PUT / DELETE | /users/me/portfolio[/:itemId] | студент | портфолио |
| GET | /users?q=&role=&skill=&min_level=&verified= | любой | поиск пользователей |
| GET | /users/:id | любой | публичный профиль |
| GET | /skills | любой | справочник навыков |
| GET | /projects?q=&status=&skill=&mine=owner\|member&page= | любой | поиск и фильтры проектов |
| POST | /projects | автор, куратор | создать проект |
| GET / PUT / DELETE | /projects/:id | чтение — любой, изменение — автор | проект с ролями и командой |
| POST | /projects/:id/status | автор | смена статуса `{status}` через машину состояний |
| POST / PUT / DELETE | /projects/:id/roles[/:roleId] | автор | роли с требованиями `{title, hours_per_week, slots, requirements:[{skill, min_level, weight}]}` |
| GET | /projects/:id/candidates?role_id= | автор | рейтинг кандидатов с причинами |
| GET | /projects/:id/team-variants | автор | варианты состава команды |
| GET / POST | /projects/:id/invitations | автор | приглашения проекта / пригласить `{user_id, role_id, message}` |
| POST | /projects/:id/applications | студент | откликнуться `{role_id, message}` |
| DELETE | /projects/:id/team/:userId | автор | исключить участника (пока идёт набор) |
| GET / POST | /projects/:id/reviews | участник | peer review: задания и оценки / оценить `{reviewee_id, skill_id, score, comment}` |
| GET | /projects/:id/messages | участник | история чата |
| GET | /invitations/me | любой | мои приглашения и отклики |
| POST | /invitations/:id/accept \| decline \| cancel | по правилам машины состояний | ответ на приглашение |
| POST / DELETE | /telegram/link | любой | одноразовая ссылка привязки / отвязать |
| GET | /notifications/me | любой | мой журнал уведомлений |
| POST | /notifications/:id/retry | владелец, куратор | повторить отправку |
| GET | /admin/users, PUT /admin/users/:id/role | куратор | пользователи и роли |
| GET | /admin/skill-verifications | куратор | навыки, ждущие подтверждения |
| POST | /admin/skill-verifications/:userId/:skillId/approve \| reject | куратор | подтвердить или отклонить |
| GET | /admin/notifications?status= | куратор | журнал всех уведомлений |
| WS | /ws/projects/:id?token= | участник | чат команды |
| GET | /health, /api/v1/health | все | проверка работы сервиса и БД, версия API |

## Развёртывание на Render + Vercel

Фронтенд собирается Vercel из `frontend/` (запросы `/api/*` проксируются на Render через `frontend/vercel.json`, чат подключается к серверу напрямую по адресу из `frontend/.env.production`). Бэкенд на Render: Root Directory `backend`, Build `go build -o bin/edumatch ./cmd/server`, Start `./bin/edumatch`, переменные `DATABASE_URL` и `JWT_SECRET`. Миграции и демо-данные применяются при старте. Проверка: `GET https://<сервер>/health` → `{"api":"v2","status":"ok"}`.

## Развёртывание на VPS (Ubuntu/Debian)

```bash
# пакеты
sudo apt install -y postgresql nginx git golang-go nodejs npm   # или Go с go.dev, Node 20+ из nodesource
sudo useradd -r -m -d /opt/edumatch edumatch
sudo -u postgres psql -c "CREATE USER edumatch PASSWORD 'надёжный-пароль'" -c "CREATE DATABASE edumatch OWNER edumatch"

# код и сборка
sudo -u edumatch git clone https://github.com/iseedeadbodies/Edumatch-Project.git /opt/edumatch
cd /opt/edumatch
sudo -u edumatch cp backend/.env.example backend/.env && sudo -u edumatch nano backend/.env   # DATABASE_URL, JWT_SECRET, TELEGRAM_*, PUBLIC_URL, ALLOWED_ORIGINS
sudo chmod 600 backend/.env
sudo -u edumatch bash -c 'cd backend && go build -o bin/edumatch ./cmd/server && go run ./cmd/seed'
sudo -u edumatch bash -c 'cd frontend && npm ci && npm run build'

# сервис и веб-сервер
sudo cp deploy/edumatch.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now edumatch
sudo cp deploy/nginx.conf /etc/nginx/sites-available/edumatch
sudo ln -s /etc/nginx/sites-available/edumatch /etc/nginx/sites-enabled/ && sudo rm -f /etc/nginx/sites-enabled/default
sudo nginx -t && sudo systemctl reload nginx
curl http://<IP-сервера>/health
```

- `Restart=always` перезапускает упавший процесс через 3 секунды. `systemctl enable` запускает сервис после перезагрузки сервера. PostgreSQL и nginx тоже стартуют как системные сервисы.
- Логи: `journalctl -u edumatch -f`. Обновление: `./deploy/deploy.sh` (git pull → тесты → сборка → перезапуск).

## Roadmap

**Сделано**
- [x] MVP: регистрация, три роли, профили с навыками и портфолио, CRUD проектов и ролей, поиск и фильтры, валидация, адаптивная вёрстка
- [x] слои handlers → services → repositories, конфиг без магических чисел, миграции и seed
- [x] алгоритм подбора с причинами, 3 варианта команды, обработка незакрытых ролей
- [x] приглашения и отклики, утверждение состава, peer review с подтверждением навыков
- [x] Telegram-бот: привязка, кнопки, уведомления автору, команды, напоминания, журнал с повторами
- [x] чат команды на WebSocket
- [x] 39 модульных тестов, `make test`
- [x] systemd-сервис, nginx, скрипт деплоя

**Планируется**
- [ ] HTTPS через Let's Encrypt (certbot) и домен
- [ ] интеграционные тесты репозиториев на тестовой БД и CI в GitHub Actions
- [ ] учёт пересечения часов студента между несколькими проектами при подборе
- [ ] загрузка файлов сертификатов (сейчас только ссылки)
- [ ] webhook вместо long polling для бота при большом числе пользователей
- [ ] рекомендации проектов студенту по его навыкам
