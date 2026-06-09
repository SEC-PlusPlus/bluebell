package redis

const(
	Prefix="bulebell:" //key前缀
	KeyPostTimeZSet="post:time" //zset 时间
	KeyPostScoreZSet="post:score"//zset 热度
	KeyPostVotedZSetPF="post:voted:"//记录用户投票类型

	KeyCommunitySetPF="community:"//set 记录每个分区下帖子id
)

func getRedisKey(key string)string{
	return Prefix+key
}