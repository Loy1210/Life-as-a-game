package commands

import (
	"database/sql"
	"fmt"
	"strconv"

	"github.com/Loy1210/Life-as-a-game/internal/context"
	"github.com/Loy1210/Life-as-a-game/internal/repository"
	"github.com/Loy1210/Life-as-a-game/internal/utilities"
)

func StartQuest(ctx *context.HandlerContext) (res string, err error) {
	// start quest epm apm
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	} 

	quest := ctx.MessageFields[1]
	epm, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return
	}
	apm, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return
	}

	_, err = repository.AddQuest(ctx.DB, ctx.M.Author.ID, quest, epm, apm)
	if utilities.IsErrDuplicate(err) {
		return fmt.Sprintf("%v already exists in the quest list", quest), nil
	}

	return fmt.Sprintf("%v was added to the quest list\nAwsome %v, Have fun with your new quest.", quest, utilities.GetName(ctx.M)), nil
}

func EndQuest(ctx *context.HandlerContext) (res string, err error) {
	// end quest
	if len(ctx.MessageFields) != 2 {
		return "Invalid syntax", nil
	}

	quest := ctx.MessageFields[1]
	result, err := repository.DeleteQuest(ctx.DB, ctx.M.Author.ID, quest)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return fmt.Sprintf("%v doesnt exists in the quest list", quest), nil
	}
	res = fmt.Sprintf("Congratulations %v on completing the quest. I hope you had a great time with %v", utilities.GetName(ctx.M), quest)
	return
}

func ModifyQuest(ctx *context.HandlerContext) (res string, err error) {
	// modify quest newEPM newAPM
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	}

	quest := ctx.MessageFields[1]
	newEPM, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return "Invalid syntax", nil
	}
	newAPM, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return "Invalid syntax", nil
	}

	result, err := repository.ModifyQuest(ctx.DB, ctx.M.Author.ID, quest, newEPM, newAPM)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return fmt.Sprintf("%v doesnt exists in the quest list", quest), nil
	}
	res = fmt.Sprintf("%v was modified", quest)
	return
}

func ViewQuests(ctx *context.HandlerContext) (res string, err error) {
	// view
	rows, err := repository.GetUserQuests(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}

	var quest string
	var epm int
	var apm int
	res = fmt.Sprintf("%v's Bar", utilities.GetName(ctx.M))
	ok := false
	for rows.Next() {
		ok = true
		rows.Scan(&quest, &epm, &apm)
		res = fmt.Sprintf("%v - %v:zap: %v:sparkles:", quest, epm, apm)
	}

	if !ok {
		return fmt.Sprintf("No quests found. Add some quests %v", utilities.GetName(ctx.M)), nil
	}

	return
}

func ProgressQuest(ctx *context.HandlerContext) (res string, err error) {
	// progress quest hrs mins
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	}

	quest := ctx.MessageFields[1]
	hrs, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return
	}
	mins, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return
	}


	epm, err := repository.GetQuestEPM(ctx.DB, ctx.M.Author.ID, quest)
	if err == sql.ErrNoRows {
		return "quest not found", nil
	}
	apm, err := repository.GetQuestAPM(ctx.DB, ctx.M.Author.ID, quest)
	if err == sql.ErrNoRows {
		return "quest not found", nil
	}

	energyReq := epm * (hrs*60 + mins)
	energy, err := repository.GetEnergy(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}
	if energyReq > energy {
		return "Energy is not sufficient. Get more sleep!", nil
	}

	energyRem := energy - energyReq
	err = repository.UpdateEnergy(ctx.DB, ctx.M.Author.ID, energyRem)
	if err != nil {
		return
	}

	aura, err := repository.GetAura(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}
	auraGain := apm * (hrs*60 + mins)
	totalAura := aura + auraGain
	err = repository.UpdateAura(ctx.DB, ctx.M.Author.ID, totalAura)
	if err != nil {
		return
	}

	return fmt.Sprintf("%v:zap: consumed\n%v progressed\n %v:sparkles: gained\n%v, you have %v:zap: %v:sparkles:",energyReq, quest, auraGain,utilities.GetName(ctx.M), energyRem, totalAura), nil
}

func ClearAllQuests(ctx *context.HandlerContext) (res string, err error){
	_, err = repository.DeleteAllQuests(ctx.DB, ctx.M.ID)
	if err != nil {
		return
	}
	return "All quests have been cleared", nil
}