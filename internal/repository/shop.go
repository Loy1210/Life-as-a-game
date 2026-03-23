package repository

import "database/sql"

func AddItem(db *sql.DB, uid string, item string, apm int) (res sql.Result, err error) {
	res, err = db.Exec("INSERT INTO shop VALUES (?, ?, ?)", uid, item, apm)
	return
}

func DeleteItem(db *sql.DB, uid string, item string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM shop WHERE uid=? AND item=?", uid, item)
	return
}

func ModifyItem(db *sql.DB, uid string, item string, apm int) (res sql.Result, err error) {
	res, err = db.Exec("UPDATE shop set apm=? WHERE uid=? and item=?", apm, uid, item)
	return
}

func GetUserItems(db *sql.DB, uid string) (rows *sql.Rows, err error) {
	rows, err = db.Query("SELECT item, apm FROM shop where uid=?", uid)
	return
}

func GetItemAPM(db *sql.DB, uid string, item string) (apm int, err error) {
	err = db.QueryRow("SELECT apm FROM shop WHERE item=?", item).Scan(&apm)
	return 
}

func DeleteAllItems(db *sql.DB, uid string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM shop WHERE uid=?", uid)
	return
}