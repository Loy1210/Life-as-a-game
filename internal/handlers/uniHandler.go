package handlers

import (
	"github.com/Loy1210/Life-as-a-game/internal/commands"
	"github.com/Loy1210/Life-as-a-game/internal/context"
)
 
func HandleUniMessages(ctx *context.HandlerContext) (res string, err error) {
	switch ctx.MessageFields[0]{
	case "/start":
		res, err = commands.StartCourse(ctx)
	case "/end":
		res, err = commands.EndCourse(ctx)
	case "/modify":
		res, err = commands.ModifyCourse(ctx)
	case "/progress":
		res, err = commands.ProgressCourse(ctx)
	case "/view":
		res, err = commands.ViewCourses(ctx)
	case "/clear":
		res, err = commands.ClearAllCourses(ctx)
	}
	return
}