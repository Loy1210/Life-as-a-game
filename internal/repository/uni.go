package repository

import "database/sql"

func AddCourse(db *sql.DB, uid string, course string, epm int, apm int) (res sql.Result, err error) {
	res, err = db.Exec("INSERT INTO uni VALUES (?, ?, ?, ?)", uid, course, epm, apm)
	return
}

func DeleteCourse(db *sql.DB, uid string, course string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM uni WHERE uid=? AND course=?", uid, course)
	return
}

func ModifyCourse(db *sql.DB, uid string, course string, epm int, apm int) (res sql.Result, err error) {
	res, err = db.Exec("UPDATE uni set epm=? apm=? WHERE uid=? and course=?", epm, apm, uid, course)
	return
}

func GetUserCourses(db *sql.DB, uid string) (rows *sql.Rows, err error) {
	rows, err = db.Query("SELECT course, epm, apm FROM uni where uid=?", uid)
	return
}

func GetCourseEPM(db *sql.DB, uid string, course string) (epm int, err error) {
	err = db.QueryRow("SELECT epm FROM bar where uid=? AND course=?", uid, course).Scan(&epm)
	return
}

func GetCourseAPM(db *sql.DB, uid string, course string) (apm int, err error) {
	err = db.QueryRow("SELECT epm FROM bar where uid=? AND course=?", uid, course).Scan(&apm)
	return
}

func DeleteAllCourses(db *sql.DB, uid string) (res sql.Result, err error) {
	res, err = db.Exec("DELETE FROM uni WHERE uid=?", uid)
	return
}