package repository

import (
	"database/sql"
)

func GetSleepEPM(db *sql.DB) (epm int, err error) {
	err = db.QueryRow("SELECT epm FROM cave WHERE action=\"sleep\"").Scan(&epm)
	return
}


