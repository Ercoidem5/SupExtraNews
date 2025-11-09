# Telegram Mini App для управления новостями

Это фронтенд Mini App для управления новостями вашего Telegram бота.

## Установка

```bash
npm install
```

## Разработка

```bash
npm run dev
```

## Сборка для production

```bash
npm run build
```

## Деплой на Vercel

1. Зарегистрируйтесь на [vercel.com](https://vercel.com)
2. Подключите репозиторий или загрузите папку `miniapp`
3. Установите переменные окружения:
   - `VITE_API_URL` - URL вашего API сервера (например: `https://your-api.example.com`)
4. После деплоя получите URL вида `https://your-app.vercel.app`
5. Добавьте этот URL в переменную окружения `MINIAPP_URL` вашего бота
6. Зарегистрируйте Mini App в @BotFather:
   - Откройте @BotFather → /mybots → выберите бота → Bot Settings → Web App
   - Вставьте URL вашего деплоя

## Настройка переменных окружения

Создайте файл `.env` в папке `miniapp`:

```env
VITE_API_URL=https://your-api.example.com
```

