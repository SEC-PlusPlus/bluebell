package logic

import (
	"bluebell/dao/mysql"
	"bluebell/modles"
)

func GetCommunityList() (_ []*modles.Community, err error) {
	//查数据库找到所有community
	return mysql.GetCommunityList()
}

func GetCommunityDetail(id int64)(*modles.CommunityDetail,error){
	return mysql.GetCommunityDetailByID(id)
}