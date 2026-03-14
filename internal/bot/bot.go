package bot

import (
	"database/sql"
	"errors"
	"os"

	"github.com/bwmarrin/discordgo"
	_ "github.com/go-sql-driver/mysql"
	
)

type Bot struct {
	Session *discordgo.Session
	DB *sql.DB
	AdminID string
	CaveID  string
	ShopID  string
	BarID   string
	UniID   string
}

func New(db *sql.DB) (*Bot, error) {
	

	token := os.Getenv("BOT_TOKEN")
	s, _ := discordgo.New("Bot " + token)

	adminID, ok := os.LookupEnv("ADMIN_ID")
	if !ok {
		return nil, errors.New("Admin ID not found!")
	}
	caveID, ok := os.LookupEnv("CAVE_ID")
	if !ok {
		return nil, errors.New("Cave ID not found!")
	}
	shopID, ok := os.LookupEnv("SHOP_ID")
	if !ok {
		return nil, errors.New("Shop ID not found!")
	}
	uniID, ok := os.LookupEnv("UNI_ID")
	if !ok {
		return nil, errors.New("Uni ID not found!")
	}
	barID, ok := os.LookupEnv("BAR_ID")
	if !ok {
		return nil, errors.New("Bar ID not found!")
	}
	return &Bot{s, db, adminID, caveID, shopID, uniID, barID}, nil
}

func (b *Bot) Start() error {
	b.Session.AddHandler(MessageHandler)
	
	err := b.Session.Open()
	if err != nil {
		return errors.New("Error in connecting to discord api")
	}
	
	return nil
}

func (b *Bot) Close() {
	b.Session.Close()
}
