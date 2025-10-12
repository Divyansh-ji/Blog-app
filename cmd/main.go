package main

import (
	"fmt"
	"os"

	"github.com/Divyansh-ji/Blog-app/internals/database"
)

func dbs() {
	database.LoadEnvVar()
	database.ConnectToDB()
	database.SyncDatabase()

}

func main() {

	fmt.Println("Welcome to blog api")
	fmt.Println(os.Getenv("DB_url"))


}
