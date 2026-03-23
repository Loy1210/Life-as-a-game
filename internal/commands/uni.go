package commands

import (
	"database/sql"
	"fmt"
	"strconv"

	"github.com/Loy1210/Life-as-a-game/internal/context"
	"github.com/Loy1210/Life-as-a-game/internal/repository"
	"github.com/Loy1210/Life-as-a-game/internal/utilities"
)

func StartCourse(ctx *context.HandlerContext) (res string, err error) {
	// start course epm apm
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	}

	course := ctx.MessageFields[1]
	epm, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return
	}
	apm, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return
	}

	_, err = repository.AddCourse(ctx.DB, ctx.M.Author.ID, course, epm, apm)
	if utilities.IsErrDuplicate(err) {
		return fmt.Sprintf("%v already exists in the list", course), nil
	}

	return fmt.Sprintf("%v is added to the list\nThats smart choice %v", course, utilities.GetName(ctx.M)), nil
}

func EndCourse(ctx *context.HandlerContext) (res string, err error) {
	// end course
	if len(ctx.MessageFields) != 2 {
		return "Invalid syntax", nil
	}

	course := ctx.MessageFields[1]
	result, err := repository.DeleteCourse(ctx.DB, ctx.M.Author.ID, course)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return fmt.Sprintf("%v doesnt exists in the list", course), nil
	}
	res = fmt.Sprintf("%v deleted from the list.\n I hope you liked th e course %v", course, utilities.GetName(ctx.M))
	return
}

func ModifyCourse(ctx *context.HandlerContext) (res string, err error) {
	// modify course newEPM newAPM
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	}

	course := ctx.MessageFields[1]
	newEPM, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return "Invalid syntax", nil
	}
	newAPM, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return "Invalid syntax", nil
	}

	result, err := repository.ModifyCourse(ctx.DB, ctx.M.Author.ID, course, newEPM, newAPM)
	if err != nil {
		return
	}

	ok := utilities.IsQueryOk(result)
	if !ok {
		return fmt.Sprintf("%v doesnt exists in the list", course), nil
	}
	res = fmt.Sprintf("%v was modified", course)
	return
}

func ViewCourses(ctx *context.HandlerContext) (res string, err error) {
	// view
	rows, err := repository.GetUserCourses(ctx.DB, ctx.M.Author.ID)
	if err != nil {
		return
	}

	var course string
	var epm int
	var apm int
	res = fmt.Sprintf("%v's Bar", utilities.GetName(ctx.M))
	ok := false
	for rows.Next() {
		ok = true
		rows.Scan(&course, &epm, &apm)
		res = fmt.Sprintf("%v - %v:zap: %v:sparkles:", course, epm, apm)
	}

	if !ok {
		return fmt.Sprintf("No courses found. Common %v, add some courses", utilities.GetName(ctx.M)), nil
	}

	return
}

func ProgressCourse(ctx *context.HandlerContext) (res string, err error) {
	// progress course hrs mins
	if len(ctx.MessageFields) != 4 {
		return "Invalid syntax", nil
	}

	course := ctx.MessageFields[1]
	hrs, err := strconv.Atoi(ctx.MessageFields[2])
	if err != nil {
		return
	}
	mins, err := strconv.Atoi(ctx.MessageFields[3])
	if err != nil {
		return
	}


	epm, err := repository.GetCourseEPM(ctx.DB, ctx.M.Author.ID, course)
	if err == sql.ErrNoRows {
		return "course not found", nil
	}
	apm, err := repository.GetCourseAPM(ctx.DB, ctx.M.Author.ID, course)
	if err == sql.ErrNoRows {
		return "course not found", nil
	}

	energyReq := epm * (hrs*60 + mins)
	energy, err := repository.GetAura(ctx.DB, ctx.M.Author.ID)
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

	return fmt.Sprintf("%v:zap: consumed\n%v progressed\n %v:sparkles: gained\n%v, you have %v:zap: %v:sparkles:",energyReq, course, auraGain,utilities.GetName(ctx.M), energyRem, totalAura), nil
}

func ClearAllCourses(ctx *context.HandlerContext) (res string, err error){
	_, err = repository.DeleteAllQuests(ctx.DB, ctx.M.ID)
	if err != nil {
		return
	}
	return "All courses have been cleared", nil
}