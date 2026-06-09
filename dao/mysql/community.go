package mysql

import (
	"bluebell/modles"
	"database/sql"

	"go.uber.org/zap"
)

func GetCommunityList() (communityList []*modles.Community,err error) {
	sqlStr := `select community_id,community_name from community`
	if err:=db.Select(&communityList,sqlStr);err!=nil{
		if err==sql.ErrNoRows{
			zap.L().Warn("there is no community in db")
			err=nil
		}
	}
	return
}

func GetCommunityDetailByID(id int64)(communityDetail *modles.CommunityDetail,err error){
	sqlStr:=`select community_id,community_name,introduction,create_time
	from community 
	where community_id=?
	`

	communityDetail=new(modles.CommunityDetail)
	if err=db.Get(communityDetail,sqlStr,id);err!=nil{
		if err==sql.ErrNoRows{
			err=ErrorInvalidID
		}
	}
	return 
}