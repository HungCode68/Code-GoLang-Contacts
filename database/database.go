package database
import (
	"database/sql"
	_ "github.com/denisenkom/go-mssqldb"
	"fmt"
	"log"
)


func InitDB() (*sql.DB, error) {
	server := "localhost"
	port := 1433
	user := "sa"
	password := "123"
	database := "Contact"

	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%d;database=%s",
		server, user, password, port, database)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, fmt.Errorf("lỗi khi mở kết nối: %w", err)
	}

	log.Println("Kết nối SQL Server thành công!")
	return db, nil
}