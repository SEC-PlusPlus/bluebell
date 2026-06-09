package mysql

import (
	"bluebell/settings"
	"fmt"
	_ "github.com/go-sql-driver/mysql" 
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

func Init(cfg *settings.MYSQLConfig)(err error){
	dsn:=fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=utf8mb4&parseTime=True",cfg.User,cfg.Password,cfg.Host,cfg.Port,cfg.Dbname)
	db,err=sqlx.Connect("mysql",dsn)
	if err!=nil{
		return err
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	return err
}

func Close(){
	_=db.Close()
}