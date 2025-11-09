package main

import (
	"fmt"
	"tgcbot/config"
)

func main() {
	cfg, err := config.LoadConfig("../../config.json")
	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %v\n", err)
		return
	}

	fmt.Println("=== Тест конфигурации TGCbot v2 ===")
	fmt.Printf("Публичный канал: %d\n", cfg.PublicChannelID)
	fmt.Printf("Чат модерации: %d\n", cfg.ModerationChatID)
	fmt.Printf("Админы: %v\n", cfg.AdminUserIDs)
	fmt.Printf("Разрешенные пользователи: %v\n", cfg.AllowedUserIDs)
	fmt.Printf("MTProto включен: %v\n", cfg.MTProto.Enabled)
	fmt.Printf("Instagram включен: %v\n", cfg.Instagram.Enabled)
	fmt.Printf("Twitter включен: %v\n", cfg.Twitter.Enabled)
	fmt.Printf("RSS включен: %v\n", cfg.RSS.Enabled)

	fmt.Println("\n=== Проверка безопасности ===")
	if len(cfg.AdminUserIDs) == 0 {
		fmt.Println("❌ КРИТИЧНО: Нет админов в конфигурации!")
	} else {
		fmt.Printf("✅ Настроено %d админов\n", len(cfg.AdminUserIDs))
	}

	if cfg.PublicChannelID == 0 {
		fmt.Println("❌ КРИТИЧНО: Не настроен публичный канал!")
	} else {
		fmt.Println("✅ Публичный канал настроен")
	}

	if cfg.ModerationChatID == 0 {
		fmt.Println("❌ КРИТИЧНО: Не настроен чат модерации!")
	} else {
		fmt.Println("✅ Чат модерации настроен")
	}

	fmt.Println("\n=== Готовность к работе ===")
	if cfg.MTProto.Enabled && cfg.PublicChannelID != 0 && len(cfg.AdminUserIDs) > 0 {
		fmt.Println("✅ Бот готов к работе!")
		fmt.Println("   - Постинг в Telegram канал: ✅")
		fmt.Println("   - Модерация новостей: ✅")
		if cfg.Instagram.Enabled {
			fmt.Println("   - Постинг в Instagram: ✅")
		}
		if cfg.Twitter.Enabled {
			fmt.Println("   - Сбор новостей с Twitter: ✅")
		}
		if cfg.RSS.Enabled {
			fmt.Println("   - Сбор новостей с RSS: ✅")
		}
	} else {
		fmt.Println("❌ Бот НЕ готов к работе!")
		fmt.Println("   Проверьте конфигурацию выше.")
	}
}
