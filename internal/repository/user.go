package repository

import "database/sql"
 
func AddUser(db *sql.DB, uid string) (err error) {
	_, err = db.Exec("INSERT INTO users (uid) VALUES (?)", uid)
	return
}

func DeleteUser(db *sql.DB, uid string) (err error) {
	_, err = db.Exec("DELETE FROM users WHERE uid=?", uid)
	return
}

func UpdateEnergy(db *sql.DB, uid string, energy int) (err error) {
	_, err = db.Exec("UPDATE users SET energy=? WHERE uid=?", energy, uid)
	return
}

func UpdateAura(db *sql.DB, uid string, aura int) (err error) {
	_, err = db.Exec("UPDATE users SET aura=? WHERE uid=?", aura, uid)
	return
}

func GetEnergy(db *sql.DB, uid string) (energy int, err error) {
	err = db.QueryRow("SELECT energy FROM users WHERE uid=?", uid).Scan(&energy)
	return
}

func GetAura(db *sql.DB, uid string) (aura int, err error) {
	err = db.QueryRow("SELECT aura FROM users WHERE uid=?", uid).Scan(&aura)
	return
}

func UserExists(db *sql.DB, uid string) (ok bool) {
	_ = db.QueryRow("SELECT EXiSTS (SELECT 1 FROM users WHERE uid=?)", uid).Scan(&ok)
	return
}
