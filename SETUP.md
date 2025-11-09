# Настройка проекта TGCbot_v2

## Безопасность

⚠️ **ВАЖНО**: Этот проект настроен для безопасной работы с чувствительными данными. Никогда не коммитьте файлы с реальными токенами!

## Настройка переменных окружения

### 1. Создайте файл .env

Скопируйте `env.example` в `.env` и заполните реальными значениями:

```bash
cp env.example .env
```

### 2. Заполните переменные в .env

Откройте `.env` и замените все значения `your_*_here` на реальные:

```env
# Telegram Bot Configuration
TELEGRAM_TOKEN=ваш_реальный_токен_бота
PUBLIC_CHANNEL_ID=-1001234567890
MODERATION_CHAT_ID=123456789
ADMIN_USER_IDS=123456789,987654321
ALLOWED_USER_IDS=123456789,987654321
TELEGRAM_CHANNELS=channel1,channel2,channel3

# OpenAI Configuration
OPENAI_TOKEN=ваш_openai_ключ

# MTProto Configuration
MT_PROTO_API_ID=12345678
MT_PROTO_API_HASH=ваш_api_hash
MT_PROTO_PHONE=+1234567890
MT_PROTO_AUTH_CODE=
MT_PROTO_USE_TEST_DC=false

# Twitter API Configuration
TWITTER_CONSUMER_KEY=ваш_consumer_key
TWITTER_CONSUMER_SECRET=ваш_consumer_secret
TWITTER_ACCESS_TOKEN=ваш_access_token
TWITTER_ACCESS_SECRET=ваш_access_secret
TWITTER_ENABLED=true
TWITTER_USERS=user1,user2,user3
TWITTER_MAX_TWEETS_PER_USER=1
TWITTER_INCLUDE_RETWEETS=false
TWITTER_INCLUDE_REPLIES=false
TWITTER_MIN_TWEET_LENGTH=50

# Instagram Configuration
INSTAGRAM_ENABLED=false
INSTAGRAM_PAGE_ACCESS_TOKEN=ваш_page_access_token
INSTAGRAM_BUSINESS_USER_ID=ваш_business_user_id
INSTAGRAM_DEFAULT_IMAGE_URL=https://example.com/default.jpg

# RSS Configuration
RSS_ENABLED=false
RSS_FEEDS=https://example.com/feed1.xml,https://example.com/feed2.xml
RSS_MAX_ITEMS_PER_FEED=3
RSS_MIN_ITEM_LENGTH=80

# General Settings
NEWS_CHECK_MINUTES=2
MAX_NEWS_LENGTH=1000
ENABLE_SMART_TRUNCATION=true
```

## Альтернативный способ: config.json

Если вы предпочитаете использовать JSON конфигурацию, скопируйте `config.json.example` в `config.json` и заполните значения:

```bash
cp config.json.example config.json
```

## Приоритет конфигурации

Система загружает конфигурацию в следующем порядке приоритета:

1. **Переменные окружения** (наивысший приоритет)
2. **config.json** (если файл существует)
3. **Значения по умолчанию** (наименьший приоритет)

Это означает, что переменные окружения всегда переопределяют значения из JSON файла.

## Запуск

```bash
go run main.go
```

## Безопасность

- Файл `.env` автоматически исключен из Git через `.gitignore`
- Файл `config.json` также исключен из Git
- Используйте только шаблонные файлы (`*.example`) для коммитов
- Никогда не коммитьте реальные токены и пароли

## Проверка безопасности

Перед коммитом всегда проверяйте:

```bash
git status
```

Убедитесь, что файлы `.env` и `config.json` не отображаются в списке изменений.
