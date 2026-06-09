package logic

import (
	"bluebell/dao/mysql"
	"bluebell/modles"
	"bluebell/pkg/jwt"
	"bluebell/pkg/snowflake"
)

func SignUp(p *modles.ParamsSignUp)(error) {
	//判断用户是否存在
	if err:=mysql.CheckUserExist(p.Username);err!=nil{
		return err
	}
	 
	//生成UID
	userID:=snowflake.GenID()
	//构造user实例
	user:=&modles.User{
		UserID: userID,
		Username: p.Username,
		Password: p.Password,
	}
	//存入数据库
	return mysql.InsertUser(user)
}

func Login(p *modles.ParamsLogin) (user *modles.User,err error){
	user=&modles.User{
		Username: p.Username,
		Password: p.Password,
	}
	//传递的user指针
	if err:=mysql.Login(user);err!=nil{
		return nil,err
	}

	//生成jwtToken
	token,err:= jwt.GenToken(user.UserID,user.Username)
	if err!=nil{
		return nil,err
	}
	user.Token=token
	return
}