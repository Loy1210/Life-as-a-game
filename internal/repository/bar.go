package repository

import "database/sql"

func AddQuest(db *sql.DB, uid string, quest string, epm int, apm int) (res sql.Result, err error) {
	res, err = db.Exec("INSERT INTO bar VALUES (?, ?, ?, ?)", uid, quest, epm, apm)
	return
}

func DeleteQuest(db *sql.DB, uid string, quest string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM bar WHERE uid=? AND quest=?", uid, quest)
	return
}

func ModifyQuest(db *sql.DB, uid string, quest string, epm int, apm int) (res sql.Result, err error) {
	_, err = db.Exec("UPDATE bar set epm=? apm=? WHERE uid=? and quest=?", epm, apm, uid, quest)
	return
}

func GetUserQuests(db *sql.DB, uid string) (rows *sql.Rows, err error) {
	rows, err = db.Query("SELECT quest, epm, apm FROM bar where uid=?", uid)
	return
}

func GetQuestEPM(db *sql.DB, uid string, quest string) (epm int, err error) {
	err = db.QueryRow("SELECT epm FROM bar where uid=? AND quest=?", uid, quest).Scan(&epm)
	return
}

func GetQuestAPM(db *sql.DB, uid string, quest string) (apm int, err error) {
	err = db.QueryRow("SELECT apm FROM bar where uid=? AND quest=?", uid, quest).Scan(&apm)
	return
}

func DeleteAllQuests(db *sql.DB, uid string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM bar WHERE uid=?", uid)
	return
}
