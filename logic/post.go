package logic

import (
	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	"bluebell/modles"
	"bluebell/pkg/snowflake"

	"go.uber.org/zap"
)

func CreatePost(p *modles.Post)(err error){
	//生成postID
	p.ID=snowflake.GenID()
	//保存到数据库
	if err=mysql.CreatePost(p);err!=nil{
		return
	}
	//保存到redis
	if err=redis.CreatePost(p.ID,p.CommunityID);err!=nil{
		return
	}
	//返回
	return
}

func GetPostByID(pid int64)(data *modles.ApiPostDetail,err error){
	//根据文章id查询文章
	post,err:=mysql.GetPostByID(pid)
	if err!=nil{
		zap.L().Error("mysql.GetPostByID failed",zap.Int64("pid",pid),zap.Error(err))
		return
	}
	//根据作者id查询用户信息
	user,err:=mysql.GetUserByID(post.AuthorID)
	if err!=nil{
		zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
		zap.Int64("author_id", post.AuthorID),
		zap.Error(err))
		return
	}
	//根据社区id查社区详情
	community,err:=mysql.GetCommunityDetailByID(post.CommunityID)
	if err!=nil{
		zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
		zap.Int64("community_id", post.CommunityID),
		zap.Error(err))
		return
	}
	//拼接
	data=&modles.ApiPostDetail{
		AuthorName: user.Username,
		Post: post,
		CommunityDetail: community,
	}
	return
}

func GetPostList(page,size int64) (data []*modles.ApiPostDetail,err error){
	posts,err:=mysql.GetPostList(page,size)
	if err!=nil{
		return nil,err
	}
	data=make([] *modles.ApiPostDetail,0,len(posts))

	for _,post:=range posts{
		//作者信息
		user,err:=mysql.GetUserByID(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
				zap.Int64("author_id", post.AuthorID),
				zap.Error(err))
			continue
		}
		//社区信息
		community,err:=mysql.GetCommunityDetailByID(post.CommunityID)
		if err!=nil{
			zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
				zap.Int64("community_id", post.CommunityID),
				zap.Error(err))
			continue
		}

		//
		postDetail:=&modles.ApiPostDetail{
			AuthorName: user.Username,
			Post: post,
			CommunityDetail: community,
		}

		data=append(data, postDetail)
	}
	return
}

func GetPostListNew(p *modles.ParamPostList) (data []modles.ApiPostDetail,err error){
	//redis查询id列表
	ids,err:=redis.GetPostIDsInOrder(p)
	if err!=nil{
		return
	}
	if len(ids)==0{
		zap.L().Warn("redis.GetPostIDsInOrder(p) return 0 data")
		return
	}
	zap.L().Debug("GetPostList2",zap.Any("ids",ids))
	//根据id查数据库帖子详情
	//返回时按给定id顺序返回
	posts,err:=mysql.GetPostListByIDs(ids)
	if err!=nil{
		return
	}
	zap.L().Debug("GetPostList2",zap.Any("posts",posts))

	//提前查好帖子的投票数
	voteData,err:=redis.GetPostVoteData(ids)
	if err!=nil{
		return
	}

	//将贴子的作者及分区信息查询出来填充到帖子中
	for index,post:=range posts{
		//根据作者id查询作者信息
		user,err:=mysql.GetUserByID(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
			zap.Int64("author_id", post.AuthorID),
			zap.Error(err))
			continue
		}
		//查询社区信息
		community,err:=mysql.GetCommunityDetailByID(post.CommunityID)
		if err!=nil{
			zap.L().Error("mysql.GetUserById(post.AuthorID) failed",
				zap.Int64("community_id", post.CommunityID),
				zap.Error(err))
			continue
		}

		postDetail:=&modles.ApiPostDetail{
			AuthorName: user.Username,
			VoteNum: voteData[index],
			Post: post,
			CommunityDetail: community,
		}
		data=append(data, *postDetail)
	}
	return
}