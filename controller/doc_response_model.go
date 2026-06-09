package controller

import "bluebell/modles"

// 通用响应（文档用）
type Response struct {
	Code int         `json:"code"` // 状态码
	Msg  string      `json:"msg"`  // 提示信息
	Data interface{} `json:"data"` // 数据
}

// 登录成功响应
type ResponseLogin struct {
	Code int    `json:"code" example:"1000"`
	Msg  string `json:"msg"  example:"success"`
	Data struct {
		UserID   string `json:"user_id"   example:"22930878128721920"`
		UserName string `json:"user_name" example:"second"`
		Token    string `json:"token"     example:"eyJhbGciOi..."`
	} `json:"data"`
}

// 帖子详情响应
type ResponsePostDetail struct {
	Code int                 `json:"code" example:"1000"`
	Msg  string              `json:"msg"  example:"success"`
	Data *modles.ApiPostDetail `json:"data"`
}

// 帖子列表响应
type ResponsePostList struct {
	Code int                     `json:"code"  example:"1000"`
	Msg  string                  `json:"msg"   example:"success"`
	Data []*modles.ApiPostDetail `json:"data"`
}

// 社区列表响应
type ResponseCommunityList struct {
	Code int                   `json:"code" example:"1000"`
	Msg  string                `json:"msg"  example:"success"`
	Data []*modles.Community `json:"data"`
}

// 社区详情响应
type ResponseCommunityDetail struct {
	Code int                    `json:"code" example:"1000"`
	Msg  string                 `json:"msg"  example:"success"`
	Data *modles.CommunityDetail `json:"data"`
}
