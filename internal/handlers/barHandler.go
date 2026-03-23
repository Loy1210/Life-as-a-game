package handlers

import (
	"github.com/Loy1210/Life-as-a-game/internal/commands"
	"github.com/Loy1210/Life-as-a-game/internal/context"
)

func HandleBarMessages(ctx *context.HandlerContext) (res string, err error){
	switch ctx.MessageFields[0]{
	case "/start":
		res, err = commands.StartQuest(ctx)
	case "/end":
		res, err = commands.EndQuest(ctx)
	case "/modify":
		res, err = commands.ModifyQuest(ctx)
	case "/progress":
		res, err = commands.ProgressQuest(ctx)
	case "/view":
		res, err = commands.ViewQuests(ctx)
	case "/clear":
		res, err = commands.ClearAllQuests(ctx)
	}
	return 
} 