package storage
import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)
func getconnection(constring string) *sql.DB {
db, err := sql.Open("postgres", constring)
fmt.Println(constring)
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