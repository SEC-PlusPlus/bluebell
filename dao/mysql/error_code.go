package mysql

import "errors"

var ErrorUserExist = errors.New("用户已存在")
var ErrorUserNotExist = errors.New("用户不存在")
var ErrorInvalidPassword = errors.New("用户名或密码错误")
var ErrorInvalidID=errors.New("无效的ID")