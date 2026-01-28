# Инструкция по настройке постинга в Instagram

## Что нужно для постинга в Instagram

Для работы постинга в Instagram через ваш бот необходимо выполнить следующие шаги:

### 1. Создание Facebook App

1. Перейдите на [Facebook Developers](https://developers.facebook.com/)
2. Войдите в свой аккаунт Facebook
3. Нажмите **"My Apps"** → **"Create App"**
4. Выберите тип приложения: **"Business"** или **"Other"**
5. Заполните информацию о приложении:
   - **App Name**: Название вашего приложения (например: "News Bot")
   - **App Contact Email**: Ваш email
   - **Business Account** (опционально): Выберите бизнес-аккаунт если есть
6. Нажмите **"Create App"**

### 2. Создание Instagram Business Account

1. Убедитесь, что у вас есть **Instagram Business Account** или **Creator Account**
   - Если у вас личный аккаунт, перейдите в настройки Instagram → **Account** → **Switch to Professional Account**
2. Подключите Instagram аккаунт к **Facebook Page**:
   - В настройках Instagram → **Account** → **Linked Accounts** → **Facebook**
   - Выберите или создайте Facebook Page

### 3. Подключение Instagram к Facebook App

1. В панели Facebook App перейдите в **"Add Product"**
2. Найдите **"Instagram"** и нажмите **"Set Up"**
3. В разделе **"Instagram"** → **"Basic Display"** или **"Graph API"**:
   - Выберите **"Graph API"** (для постинга нужен именно Graph API)
4. Добавьте **Instagram Test User** или переключите приложение в **Live Mode**

### 4. Получение Page Access Token

1. В панели Facebook App перейдите в **"Tools"** → **"Graph API Explorer"**
2. В выпадающем списке **"User or Page"** выберите вашу **Facebook Page**
3. В разделе **"Permissions"** добавьте следующие права:
   - `instagram_basic`
   - `instagram_content_publish`
   - `pages_show_list`
   - `pages_read_engagement`
4. Нажмите **"Generate Access Token"**
5. Скопируйте полученный токен - это ваш **Page Access Token**

⚠️ **Важно**: Этот токен может быть временным (short-lived). Для постоянной работы нужно создать долгоживущий токен (long-lived token).

#### Создание долгоживущего токена (Long-lived Token):

1. Откройте Graph API Explorer
2. Используйте ваш Page Access Token
3. Выполните запрос:
   ```
   GET /oauth/access_token?grant_type=fb_exchange_token&client_id={app_id}&client_secret={app_secret}&fb_exchange_token={short_lived_token}
   ```
   Где:
   - `{app_id}` - ваш App ID (находится в настройках приложения)
   - `{app_secret}` - ваш App Secret (находится в настройках приложения)
   - `{short_lived_token}` - ваш временный Page Access Token

4. Скопируйте полученный `access_token` - это ваш долгоживущий токен (действует ~60 дней)

### 5. Получение Instagram Business User ID

1. В Graph API Explorer используйте ваш **Page Access Token**
2. Выполните запрос:
   ```
   GET /me/accounts
   ```
   Это вернет список ваших Facebook Pages

3. Найдите нужную страницу и скопируйте её **ID**

4. Выполните запрос для получения Instagram Business Account ID:
   ```
   GET /{page_id}?fields=instagram_business_account
   ```
   Где `{page_id}` - ID вашей Facebook Page

5. В ответе найдите поле `instagram_business_account.id` - это ваш **Instagram Business User ID**

### 6. Настройка переменных окружения

Добавьте следующие переменные в Railway (или ваш хостинг):

```env
INSTAGRAM_ENABLED=true
INSTAGRAM_PAGE_ACCESS_TOKEN=ваш_page_access_token
INSTAGRAM_BUSINESS_USER_ID=ваш_instagram_business_user_id
INSTAGRAM_DEFAULT_IMAGE_URL=https://example.com/default-image.jpg
```

Где:
- `INSTAGRAM_ENABLED=true` - включает постинг в Instagram
- `INSTAGRAM_PAGE_ACCESS_TOKEN` - ваш Page Access Token (долгоживущий)
- `INSTAGRAM_BUSINESS_USER_ID` - ваш Instagram Business User ID
- `INSTAGRAM_DEFAULT_IMAGE_URL` - URL изображения по умолчанию (используется если у новости нет изображения)

### 7. Проверка работы

1. Убедитесь, что все переменные окружения установлены в Railway
2. Перезапустите приложение (Redeploy в Railway)
3. Создайте тестовую новость через Mini App или отправьте сообщение боту
4. Одобрите новость через Mini App или кнопку в боте
5. Проверьте ваш Instagram аккаунт - должен появиться новый пост

## Как это работает

1. **Сбор новостей**: Бот собирает новости из различных источников (Telegram каналы, Twitter, RSS)
2. **Модерация**: Новости отправляются на модерацию (в Telegram бот или Mini App)
3. **Одобрение**: Админ одобряет новость через кнопку или Mini App
4. **Публикация**: При одобрении новость автоматически публикуется:
   - В Telegram канал (через MTProto)
   - В Instagram (через Graph API) - если включено и настроено

## Требования к изображениям для Instagram

- Формат: JPG, PNG
- Минимальный размер: 600x600 пикселей
- Максимальный размер: 1080x1080 пикселей (рекомендуется)
- Соотношение сторон: 1:1 (квадрат)
- URL изображения должен быть публично доступен (HTTPS)

## Ограничения Instagram API

- **Лимит постинга**: Обычно не более 25 постов в день
- **Требования к контенту**: Изображение обязательно для постинга
- **Текст подписи**: Максимум 2200 символов
- **Хештеги**: До 30 хештегов на пост

## Решение проблем

### Ошибка "Invalid access token"

**Причина**: Токен истек или неверный

**Решение**:
1. Проверьте срок действия токена
2. Создайте новый долгоживущий токен
3. Обновите `INSTAGRAM_PAGE_ACCESS_TOKEN` в Railway

### Ошибка "Invalid user ID"

**Причина**: Неверный Instagram Business User ID

**Решение**:
1. Проверьте, что ID получен правильно через Graph API
2. Убедитесь, что Instagram аккаунт подключен к Facebook Page
3. Проверьте, что используется Business или Creator аккаунт

### Ошибка "Image URL is not accessible"

**Причина**: Изображение недоступно по URL

**Решение**:
1. Убедитесь, что URL изображения доступен публично
2. Проверьте, что URL использует HTTPS
3. Убедитесь, что изображение соответствует требованиям (формат, размер)

### Пост не публикуется

**Причина**: Различные проблемы с API

**Решение**:
1. Проверьте логи приложения в Railway
2. Убедитесь, что все переменные окружения установлены
3. Проверьте, что Instagram аккаунт не заблокирован
4. Убедитесь, что не превышен лимит постинга

## Полезные ссылки

- [Facebook Graph API Documentation](https://developers.facebook.com/docs/graph-api)
- [Instagram Graph API Documentation](https://developers.facebook.com/docs/instagram-api)
- [Graph API Explorer](https://developers.facebook.com/tools/explorer/)
- [Facebook App Dashboard](https://developers.facebook.com/apps/)
