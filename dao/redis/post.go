package redis

import (
	"bluebell/modles"

	"github.com/go-redis/redis"
)

func getIDsFormKey(key string, page,size int64) ([]string, error) {
	start:=(page-1)*size
	end:=start+size-1;
	//ZREVRANGE 按分数从大到小的顺序查询指定数量的元素
	return rdb.ZRevRange(key,start,end).Result()
}

func GetPostIDsInOrder(p *modles.ParamPostList)([]string,error){
	//从redis获取id
	//确定排序顺序
	key:=getRedisKey(KeyPostTimeZSet)
	if p.Oredr==modles.OrderScore{
		key=getRedisKey(KeyPostScoreZSet)
	}

	//确定查询的索引起点
	return getIDsFormKey(key,p.Page,p.Size)
}

// GetPostVoteData 批量查询每个帖子的赞成票数
// 入参 ids 为帖子ID列表，返回与 ids 一一对应的赞成票数切片
func GetPostVoteData(ids []string) (data []int64, err error) {
	// TxPipeline：开启一个Redis事务管道，多条命令打包执行，保证原子性
	pipeline := rdb.TxPipeline()

	// ZCount：统计ZSet中分数落在[min, max]区间内的成员数
	// ZCount(key, "1", "1") → 统计score恰好为1的成员数，即投赞成票的用户数
	for _, id := range ids {
		key := getRedisKey(KeyPostVotedZSetPF + id)
		pipeline.ZCount(key, "1", "1")
	}

	// Exec：执行管道中所有命令，返回结果切片和整体错误
	// cmders[i] 对应第i条命令的返回值
	cmders, err := pipeline.Exec()
	if err != nil {
		return nil, err
	}

	// 遍历每条命令的结果，通过类型断言取int64值，拼装成data切片
	data = make([]int64, 0, len(cmders))
	for _, cmder := range cmders {
		v := cmder.(*redis.IntCmd).Val() // ZCount返回int64，断言为IntCmd后取Val()
		data = append(data, v)
	}
	return
}
