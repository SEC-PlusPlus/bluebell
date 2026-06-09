package mysql

import (
	"bluebell/modles"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
)

const secret="second"


func CheckUserExist(username string) error {
	sqlStr := `select count(user_id) from user where username =?`
	var count int
	if err := db.Get(&count, sqlStr, username); err != nil {
		return  err
	}
	if count>0{
		return ErrorUserExist
	}
	return nil
}

// InsertUser 向数据库中插入一条新的用户记录
func InsertUser(user *modles.User)error {
	//对密码加密
	user.Password=encryptPassword(user.Password)
	//执行sql语句入库
	sqlStr := `insert into user(user_id,username,password) values(?,?,?)`
	_, err := db.Exec(sqlStr, user.UserID,user.Username,user.Password)
	return err
}


func Login(user *modles.User)(err error){
	opassword:=user.Password//登陆时密码
	sqlStr:=`select user_id,username,password from user where username=?`
	err=db.Get(user,sqlStr,user.Username)
	if err==sql.ErrNoRows{
		return ErrorUserNotExist
	}
	if err!=nil{
		//查询数据库失败
		return
	}
	//判断密码是否正确
	password:=encryptPassword(opassword)//登陆时密码加密后
	if password!=user.Password{//与数据库中的密码比较
		return ErrorInvalidPassword
	}
	return
}

// encryptPassword 对密码进行加密
func encryptPassword(oPassword string) string {
	// 创建一个新的MD5哈希对象
	h := md5.New()
	// 写入密钥作为哈希的前缀（盐值）
	h.Write([]byte(secret))
	// 将原始密码追加到哈希中，计算最终的MD5哈希并返回十六进制字符串
	return hex.EncodeToString(h.Sum([]byte(oPassword)))
}

func GetUserByID(uid int64)(user *modles.User,err error){
	user=new(modles.User)
	sqlStr:=`select user_id,username from user where user_id=?`
	err=db.Get(user,sqlStr,uid)
	return
}