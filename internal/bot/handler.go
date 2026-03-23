package bot

import (
	"fmt"
	"log"
	"strings"

	"github.com/Loy1210/Life-as-a-game/internal/context"
	"github.com/Loy1210/Life-as-a-game/internal/handlers"
	"github.com/Loy1210/Life-as-a-game/internal/repository"
	"github.com/Loy1210/Life-as-a-game/internal/utilities"
	"github.com/bwmarrin/discordgo"
)

func MessageHandler(b *Bot) func(s *discordgo.Session, m *discordgo.MessageCreate) {
	return func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.Bot {
			return
		}

		if m.Content == "!ping" {
			s.ChannelMessageSend(m.ChannelID, "Pong")
		}

		if repository.UserExists(b.DB, m.Author.ID) {
			// channel handlers
			message := strings.ToLower(m.Content)
			messageFields := strings.Fields(message)
			if len(messageFields) == 0 {
				return
			}
			
			ctx := context.New(m, s, b.DB, messageFields)
			
			var err error
			var res string
			switch m.ChannelID {
			case b.ChannelIDs.AdminID:
				res, err = handlers.HandleAdminMessages(ctx)

			case b.ChannelIDs.CaveID:
				res, err = handlers.HandleCaveMessages(ctx)

			case b.ChannelIDs.ShopID:
				res, err= handlers.HandleShopMessages(ctx)

			case b.ChannelIDs.UniID:
				res, err = handlers.HandleUniMessages(ctx)

			case b.ChannelIDs.BarID:
				res, err = handlers.HandleBarMessages(ctx)
			}

			if err != nil {
				log.Println(err)
				s.ChannelMessageSend(m.ChannelID, "Something went wrong...")
			}
			s.ChannelMessageSend(m.ChannelID, res)
			return
		}
		// signup
		if m.ChannelID == b.ChannelIDs.CaveID && m.Content == "/signup" {
			err := repository.AddUser(b.DB, m.Author.ID)
			if err != nil {
				log.Println(err)
				s.ChannelMessageSend(m.ChannelID, "SignUp failed!")
				return
			}

			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Sign up successful\n%v, welcome to Life as a Game", utilities.GetName(m)))
			return
		}

		s.ChannelMessageSend(m.ChannelID, "SignUp in cave to perform any actions")
	}
}
