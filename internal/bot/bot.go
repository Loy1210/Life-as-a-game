package bot

import (
	"database/sql"

	"github.com/bwmarrin/discordgo"
	_ "github.com/go-sql-driver/mysql"
	"github.com/Loy1210/Life-as-a-game/internal/config"
)

type Bot struct {
	Session *discordgo.Session
	DB *sql.DB
	ChannelIDs config.ChannelIDs
}

func New(botToken string, db *sql.DB, channelIDs config.ChannelIDs) (*Bot) {
	s, _ := discordgo.New("Bot " + botToken)

	return &Bot{s, db, channelIDs}
}

func (b *Bot) Start() error {
	b.Session.AddHandler(MessageHandler(b))
	
	err := b.Session.Open()
	if err != nil {
		return err
	}
	return nil
}

func (b *Bot) Close() {
	b.Session.Close()
}
