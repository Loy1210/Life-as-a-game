package handlers

import (
	"github.com/Loy1210/Life-as-a-game/internal/commands"
	"github.com/Loy1210/Life-as-a-game/internal/context"
)

func HandleShopMessages(ctx *context.HandlerContext) (res string, err error) {
	switch ctx.MessageFields[0] {
	case "/add":
		res, err = commands.AddItem(ctx)
	case "/delete":
		res, err = commands.DeleteItem(ctx)
	case "/modify":
		res, err = commands.ModifyItem(ctx)
	case "/menu":
		res, err = commands.ViewItems(ctx)
	case "/rent":
		res, err = commands.RentItem(ctx)
	case "/clear":
		res, err = commands.ClearAllItems(ctx)
	}
	return
}
