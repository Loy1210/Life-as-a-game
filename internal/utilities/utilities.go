package utilities

import (
	"database/sql"

	"github.com/bwmarrin/discordgo"
	"github.com/go-sql-driver/mysql"
)

func GetName(m *discordgo.MessageCreate) (name string) {
	name = m.Author.GlobalName
	if name == "" {
		name = m.Author.Username
	}
	return
}

func IsErrDuplicate(err error) bool {
	mySQLErr, ok := err.(*mysql.MySQLError)
	if ok && mySQLErr.Number == 1062 {
		return true
	}
	return false
}

func IsQueryOk(res sql.Result) bool {
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return false
	}
	return true
}