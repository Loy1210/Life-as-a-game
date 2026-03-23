package commands

import (
	"database/sql"
	"fmt"
	"strconv"

	"github.com/Loy1210/Life-as-a-game/internal/context"
	"github.com/Loy1210/Life-as-a-game/internal/repository"
	"github.com/Loy1210/Life-as-a-game/internal/utilities"
)

func AddItem(ctx *context.HandlerContext) (res string, err error) {
	// add item apm
	if len(ctx.MessageFields) != 3 {
		return "Invalid syntax!", nil
	}

	item := ctx.MessageFields[1]
	apm, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return "Invalid syntax!", nil
	}

	_, err = repository.AddItem(ctx.DB, ctx.M.Author.ID, item, apm)
	if err != nil {
		ok := utilities.IsErrDuplicate(err)
		if ok {
			return "Item already exists", nil
		}
		return
	}

	res = item + " added to shop"
	return
}

func DeleteItem(ctx *context.HandlerContext) (res string, err error) {
	// delete item
	if len(ctx.MessageFields) != 2 {
		return "Invalid syntax", nil
	}

	item := ctx.MessageFields[1]
	result, err := repository.DeleteItem(ctx.DB, ctx.M.Author.ID, item)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return "Item doesnt exists", nil
	}
	res = item + " deleted from shop"
	return
}

func ModifyItem(ctx *context.HandlerContext) (res string, err error) {
	// modify item newApm
	if len(ctx.MessageFields) != 3 {
		return "Invalid syntax", nil
	}

	item := ctx.MessageFields[1]
	newApm, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return "Invalid syntax", nil
	}

	result, err := repository.ModifyItem(ctx.DB, ctx.M.Author.ID, item, newApm)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return "Item doesnt exists", nil
	}
	res = item + " got modified"
	return
}

func ViewItems(ctx *context.HandlerContext) (res string, err error){
	rows, err := repository.GetUserItems(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}

	var item string
	var apm int
	res = "Shop menu"
	ok := false
	for rows.Next() {
		ok = true
		rows.Scan(&item,&apm)
		res =res + fmt.Sprintf("\n%v - %v:sparkles:", item, apm) 
	}

	if !ok {
		return "No items found", nil
	} 

	return 
}

func RentItem(ctx *context.HandlerContext) (res string, err error){
	// rent item hrs mins
	if len(ctx.MessageFields) != 4{
		return "Invalid syntax", nil
	}

	item := ctx.MessageFields[1]
	hrs, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return
	}
	mins, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return
	}

	apm, err := repository.GetItemAPM(ctx.DB, ctx.M.Author.ID, item)
	if err == sql.ErrNoRows{
		return fmt.Sprintf("%v is not available in the shop", item), nil
	} else if err != nil {
		return
	}

	auraReq := apm * (hrs * 60 + mins)
	aura, err := repository.GetAura(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}
	if auraReq > aura {
		return fmt.Sprintf("%v, your aura is not sufficient. Grind more aura!\nRequired aura - %v:sparkles: Your aura - %v:sparkles:", utilities.GetName(ctx.M), auraReq, aura), nil
	}
	
	auraRem := aura - auraReq
	err = repository.UpdateAura(ctx.DB, ctx.M.Author.ID, auraRem)
	if err != nil {
		return
	}

	return fmt.Sprintf("%v:sparkles: consumed\n%v rented for %vhrs %vmins\n %v, you have %v:sparkles: left",auraReq, item, hrs, mins,utilities.GetName(ctx.M), auraRem ), nil
}

func ClearAllItems(ctx *context.HandlerContext) (res string, err error){
	_, err = repository.DeleteAllItems(ctx.DB, ctx.M.ID)
	if err != nil {
		return
	}
	return "All items have been cleared", nil
}