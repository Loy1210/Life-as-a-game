package commands

import (
	"fmt"
	"strconv"

	"github.com/Loy1210/Life-as-a-game/internal/context"
	"github.com/Loy1210/Life-as-a-game/internal/repository"
	"github.com/Loy1210/Life-as-a-game/internal/utilities"
)

func DeleteAccount(ctx *context.HandlerContext) (res string, err error) {
	err = repository.DeleteUser(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return 
	}
	res = fmt.Sprintf("%v, your account has been deleted.\nThank you for trying the game. Feel free to signup again.", utilities.GetName(ctx.M))
	return
}

func Sleep(ctx *context.HandlerContext) (res string, err error) {
	// sleep hrs mins
	if len(ctx.MessageFields) != 3 {
		return "Invalid syntax!", nil
	}

	hrs, hrsErr := strconv.Atoi(ctx.MessageFields[1])
	mins, minsErr := strconv.Atoi(ctx.MessageFields[2])
	if hrsErr != nil || minsErr != nil {
		return "Invalid syntax!", nil
	}

	epm, err := repository.GetSleepEPM(ctx.DB)
	if err != nil {
		return
	}

	energy := (hrs * 60 * epm) + (mins * epm)

	err = repository.UpdateEnergy(ctx.DB, ctx.M.Author.ID, energy)
	if err != nil {
		return
	}
	err = repository.UpdateAura(ctx.DB, ctx.M.Author.ID, 0)
	if err != nil {
		return
	}

	res = fmt.Sprintf("Guten Morgen %v!\nYou have gained %v:zap:. Spend wisely.", utilities.GetName(ctx.M), energy)
	return
}

func GetStatus(ctx *context.HandlerContext) (res string, err error) {
	aura, err := repository.GetAura(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}
	energy, err := repository.GetEnergy(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}
	return fmt.Sprintf("Energy - %v:zap:\nAura - %v:sparkles:", energy, aura), nil
}
