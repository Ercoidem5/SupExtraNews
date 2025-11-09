# Инструкция по деплою на Railway

## Быстрая настройка

### 1. Подключение репозитория

1. Зайдите на [railway.app](https://railway.app)
2. Нажмите "New Project"
3. Выберите "Deploy from GitHub repo"
4. Выберите ваш репозиторий

### 2. Установка переменных окружения

В Railway откройте ваш проект → вкладка **Variables** и добавьте:

#### Обязательные переменные:

```
TELEGRAM_TOKEN=ваш_токен_от_BotFather
ADMIN_USER_IDS=ваш_telegram_user_id
ALLOWED_USER_IDS=ваш_telegram_user_id
```

#### Опциональные (можно оставить пустыми):

```
API_PORT=8080
MINIAPP_URL=https://your-miniapp.vercel.app

# Отключите ненужные компоненты если они не настроены:
MT_PROTO_ENABLED=false
TWITTER_ENABLED=false
INSTAGRAM_ENABLED=false
RSS_ENABLED=false
OPENAI_ENABLED=false
```

### 3. Railway автоматически:

- Определит что это Go проект
- Соберет приложение (`go build`)
- Запустит `./tgcbot_v2`
- Установит переменную `PORT` автоматически

### 4. Получение URL API

После деплоя:

1. Откройте вкладку **Settings** в Railway
2. Найдите секцию **Networking**
3. Нажмите **Generate Domain**
4. Скопируйте URL (например: `https://your-project.railway.app`)
5. Используйте этот URL в `VITE_API_URL` для Mini App

### 5. Проверка работы

1. Откройте вкладку **Deployments**
2. Выберите последний деплой
3. Откройте **View Logs**
4. Должны увидеть: `"Starting news aggregator"`

## Решение проблем

### Ошибка "Not Found" при запуске

**Причина:** Отсутствует `TELEGRAM_TOKEN`

**Решение:**
1. Убедитесь что `TELEGRAM_TOKEN` установлен в Variables
2. Проверьте что токен правильный (без пробелов, кавычек)
3. Перезапустите деплой (Redeploy)

### Ошибка "failed to start moderator"

**Причина:** Неверный токен или проблемы с Telegram API

**Решение:**
1. Проверьте токен в @BotFather
2. Убедитесь что бот не заблокирован
3. Проверьте логи на наличие других ошибок

### API не отвечает

**Причина:** Порт не настроен или не открыт

**Решение:**
1. Railway автоматически устанавливает `PORT` - код использует его
2. Убедитесь что в Settings → Networking есть Public Domain
3. Проверьте что API сервер запустился (в логах должно быть "Starting API server")

## Минимальная конфигурация для теста

Если хотите просто проверить что все работает:

```
TELEGRAM_TOKEN=ваш_токен
ADMIN_USER_IDS=ваш_id
ALLOWED_USER_IDS=ваш_id
MT_PROTO_ENABLED=false
TWITTER_ENABLED=false
INSTAGRAM_ENABLED=false
RSS_ENABLED=false
OPENAI_ENABLED=false
```

Это запустит только бота с модерацией и API сервером.

## Получение Telegram User ID

Если не знаете свой User ID:

1. Напишите боту [@userinfobot](https://t.me/userinfobot)
2. Он покажет ваш ID
3. Используйте этот ID в `ADMIN_USER_IDS` и `ALLOWED_USER_IDS`

