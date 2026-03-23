package handlers

import (
	"github.com/Loy1210/Life-as-a-game/internal/commands"
	"github.com/Loy1210/Life-as-a-game/internal/context"
)

func HandleCaveMessages(ctx *context.HandlerContext) (res string, err error) {
	switch ctx.MessageFields[0] {
	case "/signup":
		res = "Account already exists!"
	case "/sleep":
		res, err = commands.Sleep(ctx)
	case "/delete_account":
		res, err = commands.DeleteAccount(ctx)
	case "/status":
		res, err = commands.GetStatus(ctx)
	}
	return
}
