package test

import (
	"fmt"
	"tgcbot/config"
)

func TestConfig() {
	cfg, err := config.LoadConfig("../config.json")
	if err != nil {
		fmt.Printf("Ошибка загрузки конфигурации: %v\n", err)
		return
	}

	fmt.Println("=== Тест конфигурации ===")
	fmt.Printf("Публичный канал: %d\n", cfg.PublicChannelID)
	fmt.Printf("Чат модерации: %d\n", cfg.ModerationChatID)
	fmt.Printf("Админы: %v\n", cfg.AdminUserIDs)
	fmt.Printf("MTProto включен: %v\n", cfg.MTProto.Enabled)
	fmt.Printf("Instagram включен: %v\n", cfg.Instagram.Enabled)
	fmt.Printf("Twitter включен: %v\n", cfg.Twitter.Enabled)
	fmt.Printf("RSS включен: %v\n", cfg.RSS.Enabled)

	if cfg.MTProto.Enabled && cfg.PublicChannelID != 0 && len(cfg.AdminUserIDs) > 0 {
		fmt.Println("✅ Бот готов к работе!")
		fmt.Println("   - Постинг в Telegram канал: ✅")
		fmt.Println("   - Модерация новостей: ✅")
		if cfg.Instagram.Enabled {
			fmt.Println("   - Постинг в Instagram: ✅")
		}
	} else {
		fmt.Println("❌ Бот НЕ готов к работе!")
		fmt.Println("   Проверьте конфигурацию выше.")
	}
}
