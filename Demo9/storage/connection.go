package storage
import (
	"database/sql"
	"fmt"
)
func getconnection(constring string) *sql.DB {
db, err := sql.Open("postgres", constring)
if err != nil {
		fmt.Println("DbConfig Error ", err)
		panic("Connection parameters are wrong") 
	}
	err = db.Ping()
	if err != nil {		
		fmt.Println("Connection Error ", err)
		panic("Connection can not be established") 
	}
	return db
}