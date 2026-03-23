package context

import (
	"database/sql"

	"github.com/bwmarrin/discordgo"
)

type HandlerContext struct {
	M  *discordgo.MessageCreate
	S  *discordgo.Session
	DB *sql.DB
	MessageFields []string
}

func New(m *discordgo.MessageCreate, s *discordgo.Session, db *sql.DB, messageFields []string) *HandlerContext {
	return &HandlerContext{
		m,
		s,
		db,
		messageFields,
	}
}
