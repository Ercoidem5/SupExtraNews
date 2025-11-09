# TGC Bot v2

Telegram news aggregator bot that collects and forwards messages from multiple sources.

## Features

- Aggregates news from multiple Telegram channels
- Supports Twitter integration
- Publishes posts to Instagram (Business account via Graph API)
- RSS feeds aggregation
- Configurable update intervals
- Smart message truncation
- Source attribution
- Graceful shutdown handling

## Installation

1. Clone the repository:
```bash
git clone https://github.com/yourusername/tgcbot_v2.git
cd tgcbot_v2
```

2. Install dependencies:
```bash
go mod download
```

3. Create a configuration file named `config.json` in the root directory with the following structure:
```json
{
    "telegram_token": "your_bot_token",
    "channel_id": -1001234567890,
    "admin_user_ids": [123456789],
    "allowed_user_ids": [123456789],
    "telegram_channels": [
        "channel1",
        "channel2"
    ],
    "mtproto": {
        "api_id": 12345,
        "api_hash": "your_api_hash",
        "phone": "+1234567890",
        "enabled": true,
        "auth_code": "",
        "use_test_dc": false
    },
    "twitter": {
        "consumer_key": "your_consumer_key",
        "consumer_secret": "your_consumer_secret",
        "access_token": "your_access_token",
        "access_secret": "your_access_secret",
        "enabled": false,
        "users": ["user1", "user2"],
        "max_tweets_per_user": 1,
        "include_retweets": false,
        "include_replies": false,
        "min_tweet_length": 50
    },
    "instagram": {
        "enabled": true,
        "page_access_token": "your_fb_page_access_token",
        "instagram_business_user_id": "17841400000000000",
        "default_image_url": "https://example.com/fallback.jpg"
    },
    "rss": {
        "enabled": true,
        "feeds": [
            "https://rss.nytimes.com/services/xml/rss/nyt/World.xml",
            "https://www.reddit.com/r/worldnews/.rss"
        ],
        "max_items_per_feed": 3,
        "min_item_length": 100
    },
    "news_check_minutes": 2,
    "max_news_length": 1000,
    "enable_smart_truncation": true
}
```

## Usage

1. Build the application:
```bash
go build
```

2. Run the bot:
```bash
./tgcbot_v2
```

## Configuration

### Telegram Bot Token
- Create a new bot using [@BotFather](https://t.me/BotFather)
- Copy the provided token to the `telegram_token` field

### MTProto Configuration
- Get API ID and Hash from [Telegram's API development tools](https://my.telegram.org/apps)
- Set your phone number in the `phone` field
- The `auth_code` will be filled automatically during first run

### Channel Configuration
- Add channel usernames or IDs to the `telegram_channels` array
- Set the target channel ID in `channel_id`
- Add admin and allowed user IDs to their respective arrays

## Development

### Project Structure
```
tgcbot_v2/
├── aggregator/     # News aggregation logic
├── config/         # Configuration handling
├── mtproto/        # MTProto client implementation
├── main.go         # Application entry point
└── config.json     # Configuration file
```

### Adding New Features
1. Create a new package for the feature
2. Implement the required interfaces
3. Add configuration options if needed
4. Update the aggregator to use the new feature

## License

MIT License 