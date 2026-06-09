package controller

import (
	"bluebell/dao/mysql"
	"bluebell/logic"
	"bluebell/modles"
	"bluebell/utils"
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// SignUpHandler 用户注册
// @Summary        用户注册
// @Description    创建新用户账号
// @Tags           用户
// @Accept         json
// @Produce        json
// @Param          data  body      modles.ParamsSignUp  true  "注册信息"
// @Success        200   {object}  Response             "注册成功"
// @Router         /signup [post]
func SignUpHandler(c *gin.Context) {
	//1.参数校验
	p:=new (modles.ParamsSignUp)
	if err:=c.ShouldBindJSON(p);err!=nil{
		//记录日志
		zap.L().Error("Signup with invalid param",zap.Error(err))
		//判断错误是不是validator类型错误
		errs,ok:=err.(validator.ValidationErrors)
		if !ok{
			ResponseError(c,CodeInvalidParam)
			return
		}
		ResponseErrorWithMsg(c,CodeInvalidParam,utils.RemoveTopStruct(errs.Translate(utils.Trans)))
		return
	}
	//2.业务处理
	if err:=logic.SignUp(p);err!=nil{
		if errors.Is(err,mysql.ErrorUserExist){
			ResponseError(c,CodeUserExist)
			return
		}
		ResponseError(c,CodeServerBusy)
		return
	}
	//3.返回响应
	ResponseSuccess(c,nil)
}

// LoginHandler 用户登录
// @Summary        用户登录
// @Description    用户名密码登录，返回 JWT Token
// @Tags           用户
// @Accept         json
// @Produce        json
// @Param          data  body      modles.ParamsLogin  true  "登录信息"
// @Success        200   {object}  ResponseLogin       "登录成功"
// @Router         /login [post]
func LoginHandler(c *gin.Context) {
	//获取请求惨及请求校验
	p:=new(modles.ParamsLogin)
	if err:=c.ShouldBindJSON(p);err!=nil{
		//记录日志
		zap.L().Error("Login with invalid param",zap.Error(err))
		//判断错误是不是validator类型错误
		errs,ok:=err.(validator.ValidationErrors)
		if !ok{
			ResponseError(c,CodeInvalidParam)
			return
		}
		ResponseErrorWithMsg(c,CodeInvalidParam,utils.RemoveTopStruct(errs.Translate(utils.Trans)))
		return
	}
	//业务逻辑
	user,err:=logic.Login(p)
	if err!=nil{
		zap.L().Error("logic.Login failed",zap.String("username",p.Username),zap.Error(err))
		if errors.Is(err,mysql.ErrorUserNotExist){
			ResponseError(c,CodeUserNotExist)
			return
		}
		ResponseError(c,CodeInvalidParam)
		return
	}
	//返回响应
	ResponseSuccess(c,gin.H{
		"user_id":fmt.Sprintf("%d", user.UserID),//id值大于js界限
		"user_name":user.Username,
		"token":user.Token,
	})
}