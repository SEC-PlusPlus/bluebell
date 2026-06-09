package controller

import (
	"bluebell/logic"
	"bluebell/modles"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)


// CreatePostHandler 创建帖子
// @Summary        创建帖子
// @Description    登录用户发布新帖子
// @Tags           帖子
// @Accept         json
// @Produce        json
// @Param          data  body      modles.Post  true  "帖子内容(title/content/community_id)"
// @Security       ApiKeyAuth
// @Success        200   {object}  Response     "创建成功"
// @Router         /post [post]
func CreatePostHandler(c *gin.Context) {
	//获取参数及其校验
	var p =new(modles.Post)
	if err:=c.ShouldBindJSON(p);err!=nil{
		zap.L().Error("ShouldBindJSON failed",zap.Error(err))
		ResponseError(c,CodeServerBusy)
		return
	}
	//从c取到当前登录的userID
	userID,err:=GetCurrentUser(c)
	if err!=nil{
		ResponseError(c,CodeNeedLogin)
		return
	}
	p.AuthorID=userID
	//创捷帖子
	if err:=logic.CreatePost(p);err!=nil{
		zap.L().Error("logic.CreatePost failed",zap.Error(err))
		ResponseError(c,CodeServerBusy)
		return
	}
	//响应
	ResponseSuccess(c,nil)
}

// GetPostDetailHandler 获取帖子详情
// @Summary        获取帖子详情
// @Description    根据帖子ID获取帖子完整信息（含作者、社区、投票数）
// @Tags           帖子
// @Accept         json
// @Produce        json
// @Param          id   path      int  true  "帖子ID"
// @Security       ApiKeyAuth
// @Success        200  {object}  ResponsePostDetail  "帖子详情"
// @Router         /post/{id} [get]
func GetPostDetailHandler(c *gin.Context) {
	//获取帖子id
	pidStr:=c.Param("id")
	pid,err:=strconv.ParseInt(pidStr,10,64)
	if err!=nil{
		zap.L().Error("get post detail with invalid param",zap.Error(err))
		ResponseError(c,CodeInvalidParam)
		return
	}
	//根据帖子id查数据库
	data,err:=logic.GetPostByID(pid)
	if err!=nil{
		zap.L().Error("get post id failed",zap.Error(err))
		ResponseError(c,CodeServerBusy)
		return
	}

	//返回响应
	ResponseSuccess(c,data)
}

// GetPostListHandler 分页获取帖子列表（旧版，按时间排序）
// @Summary        分页获取帖子列表
// @Description    按发布时间倒序分页获取帖子
// @Tags           帖子
// @Accept         json
// @Produce        json
// @Param          offset  query     int  false  "偏移量"  default(1)
// @Param          limit   query     int  false  "每页数"  default(10)
// @Security       ApiKeyAuth
// @Success        200     {object}  ResponsePostList  "帖子列表"
// @Router         /posts [get]
func GetPostListHandler(c *gin.Context) {
	//获取分页
	pageStr:=c.Query("offset")
	sizeStr:=c.Query("limit")

	

	page,err:=strconv.ParseInt(pageStr,10,64)
	if err!=nil{
		page=1
	}
	size,err:=strconv.ParseInt(sizeStr,10,64)
	if err!=nil{
		size=10
	}

	data,err:=logic.GetPostList(page,size)
	if err!=nil{
		zap.L().Error("logic.GetPostList() failed",zap.Error(err))
		ResponseError(c,CodeServerBusy)
		return
	}

	ResponseSuccess(c,data)
}

// GetPostListHandler2 获取帖子列表（新版，支持按时间/分数排序）
// @Summary        获取帖子列表v2
// @Description    支持按发布时间(time)或热度分数(score)排序获取帖子列表
// @Tags           帖子
// @Accept         json
// @Produce        json
// @Param          page   query     int     false  "页码"        default(1)
// @Param          size   query     int     false  "每页数量"    default(10)
// @Param          order  query     string  false  "排序依据"    Enums(time, score)  default(time)
// @Security       ApiKeyAuth
// @Success        200    {object}  ResponsePostList  "帖子列表"
// @Router         /posts2 [get]
func GetPostListHandler2(c *gin.Context) {
	//解析参数:page size order
	p:=&modles.ParamPostList{
		Page: 1,
		Size: 10,
		Oredr:modles.OrderTime ,
	}
	//c.ShouldBind()  根据请求的数据类型选择相应的方法去获取数据
	//c.ShouldBindJSON() 如果请求中携带的是json格式的数据，才能用这个方法获取到数据
	if err:=c.ShouldBindQuery(p);err!=nil{
		zap.L().Error("GetPostListHandler2 with invalid params", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//逻辑层
	data,err:=logic.GetPostListNew(p)
	if err!=nil{
		zap.L().Error("logic.GetPostList() failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c,data)
}