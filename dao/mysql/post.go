package mysql

import (
	"bluebell/modles"
	"strings"

	"github.com/jmoiron/sqlx"
)

func CreatePost(p *modles.Post)(err error){
	sqlStr:=`insert into post(
	post_id,title,content,author_id,community_id)
	values(?,?,?,?,?)`
	_,err=db.Exec(sqlStr,p.ID,p.Title,p.Content,p.AuthorID,p.CommunityID)
	return
}

func GetPostByID(pid int64)(post *modles.Post,err error){
	post=new(modles.Post)
	sqlStr:=`select post_id,title,content,author_id,community_id,create_time
	from post
	where post_id=?`

	err=db.Get(post,sqlStr,pid)
	return
}

func GetPostList(page,size int64)(posts []*modles.Post,err error){
	sqlStr:=`select
	post_id,title,content,author_id,community_id,create_time
	from post
	limit ?,?`

	posts=make([]*modles.Post,0,2)
	err=db.Select(&posts,sqlStr,(page-1)*size,size)
	return
}

// GetPostListByIDs 根据帖子ID列表批量查询帖子，并按传入的IDs顺序排序
func GetPostListByIDs(ids []string) (postList []*modles.Post, err error) {
	sqlStr := `select post_id, title, content, author_id, community_id, create_time
	from post
	where post_id in (?)
	order by FIND_IN_SET(post_id, ?)
	`

	// sqlx.In：将 sql 中 in (?) 的占位符按切片 ids 的长度展开为 (?,?,?...)
	//          同时将 FIND_IN_SET 的 ? 绑定为逗号拼接的字符串
	// 例如 ids=["a","b","c"] 时，展开后为 in (?,?,?) ，args=["a","b","c","a,b,c"]
	query, args, err := sqlx.In(sqlStr, ids, strings.Join(ids, ","))
	if err != nil {
		return nil, err
	}

	// db.Rebind：将 ? 占位符转换为数据库特定的占位符（MySQL 不变，PostgreSQL 变 $1,$2...）
	query = db.Rebind(query)

	// db.Select：执行查询，将多行结果扫描到 postList 切片中
	err = db.Select(&postList, query, args...)
	return
}