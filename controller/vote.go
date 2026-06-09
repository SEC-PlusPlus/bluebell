package controller

import (
	"bluebell/logic"
	"bluebell/modles"
	"bluebell/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// PostVoteController 帖子投票
// @Summary        帖子投票
// @Description    对帖子投赞成票(1)、反对票(-1)或取消投票(0)
// @Tags           投票
// @Accept         json
// @Produce        json
// @Param          data  body      modles.ParamVoteData  true  "投票数据"
// @Security       ApiKeyAuth
// @Success        200   {object}  Response              "投票成功"
// @Router         /vote [post]
func PostVoteController(c *gin.Context) {
	//参数校验
	p:=new(modles.ParamVoteData)
	if err:=c.ShouldBindJSON(p);err!=nil{
		errs,ok:=err.(validator.ValidationErrors)
		if !ok{
			ResponseError(c,CodeInvalidParam)
			return
		}
		errDate:=utils.RemoveTopStruct(errs.Translate(utils.Trans))
		ResponseErrorWithMsg(c,CodeInvalidParam,errDate)
		return
	}
	//获取当前用户ID
	userID,err:=GetCurrentUser(c)
	if err!=nil{
		ResponseError(c,CodeNeedLogin)
		return
	}
	//投票业务逻辑
	if err:=logic.VoteForPost(userID,p);err!=nil{
		zap.L().Error("logic.VoteForPost failed",zap.Error(err))
		ResponseError(c,CodeServerBusy)
		return
	}
	ResponseSuccess(c,nil)
}