package controller

import (
	"bluebell/logic"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CommunityHandler 获取社区列表
// @Summary        获取社区列表
// @Description    返回所有社区的ID和名称
// @Tags           社区
// @Accept         json
// @Produce        json
// @Security       ApiKeyAuth
// @Success        200  {object}  ResponseCommunityList  "社区列表"
// @Router         /community [get]
func CommunityHandler(c *gin.Context) {
	//查询所有社区(community_id,commuity_name)
	data,err:=logic.GetCommunityList()
		if err!=nil{
			zap.L().Error("logic.GetCommunityList() failed",zap.Error(err))
			ResponseError(c,CodeServerBusy)
			return
		}
		ResponseSuccess(c,data)
}

// CommunityDetailHandler 获取社区详情
// @Summary        获取社区详情
// @Description    根据社区ID获取社区详细信息（含简介、创建时间）
// @Tags           社区
// @Accept         json
// @Produce        json
// @Param          id   path      int  true  "社区ID"
// @Security       ApiKeyAuth
// @Success        200  {object}  ResponseCommunityDetail  "社区详情"
// @Router         /community/{id} [get]
func CommunityDetailHandler(c *gin.Context) {
	//获取id
	idStr:=c.Param("id")
	id,err:=strconv.ParseInt(idStr,10,64)
	if err!=nil{
		ResponseError(c,CodeInvalidParam)
		return
	}

	//查询社区详情
	communityDetail,err:=logic.GetCommunityDetail(id)
	if err!=nil{
		ResponseError(c,CodeServerBusy)
		return
	}
	ResponseSuccess(c,communityDetail)
}