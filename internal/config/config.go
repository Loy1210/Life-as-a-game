package config

import (
	"errors"
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	BotToken    string
	ChannelIDs  ChannelIDs
}

type ChannelIDs struct {
	AdminID string
	BarID   string
	CaveID  string
	UniID   string
	ShopID  string
}

func Load() (*Config, error){
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	dbURL, ok := os.LookupEnv("DATABASE_URL")
	if !ok {
		return nil, errors.New("Database url not found")
	}
	botToken, ok := os.LookupEnv("BOT_TOKEN")
	if !ok {
		return nil, errors.New("Bot token not found")
	}
	adminID, ok := os.LookupEnv("ADMIN_ID")
	if !ok {
		return nil, errors.New("Admin ID not found")
	}
	caveID, ok := os.LookupEnv("CAVE_ID")
	if !ok {
		return nil, errors.New("Cave ID not found")
	}
	shopID, ok := os.LookupEnv("SHOP_ID")
	if !ok {
		return nil, errors.New("Shop ID not found")
	}
	barID, ok := os.LookupEnv("BAR_ID")
	if !ok {
		return nil, errors.New("Bar ID not found")
	}
	uniID, ok := os.LookupEnv("UNI_ID")
	if !ok {
		return nil, errors.New("Uni ID not found")
	}

	channelIDs := ChannelIDs{
		adminID,
		barID,
		caveID,
		uniID,
		shopID,
	}

	config := Config{
		dbURL,
		botToken,
		channelIDs,
	}

	return &config, nil
}
