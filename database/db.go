package database

import (
    "database/sql"
    "einvoice/utils"
    "fmt"

    _ "github.com/sijms/go-ora/v2"
)

var dbVar *sql.DB

func SetDb(db *sql.DB) {
    dbVar = db
}

func GetDb() *sql.DB {
    if dbVar == nil {
        ConnectDB()
    }

    return dbVar
}

func ConnectDB() {
    username := utils.Setting.DB_USER
    pwd := utils.Setting.DB_PASSWORD
    url := utils.Setting.DB_URL
    connStr := fmt.Sprintf("oracle://%s:%s@%s", username, pwd, url)
    db, err := sql.Open("oracle", connStr)
    // dsn := fmt.Sprintf(`user="%s" password="%s" connectString="%s" heterogeneousPool=false standaloneConnection=false`, config.Config("DB_USER"), config.Config("DB_PASSWORD"), config.Config("DB_URL"))
    // fmt.Println(dsn)
    // DB, err := sql.Open("godror", dsn)

    if err != nil {
        utils.LogError(err)
    } else {
        db.SetMaxOpenConns(10)
        db.SetMaxIdleConns(5)
        SetDb(db)
        utils.LogInfo("Connection Opened to Database")
    }
}
