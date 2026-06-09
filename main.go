// @title           bluebell
// @version         1.0
// @description     bluebell社区论坛API
// @termsOfService  http://swagger.io/terms/
// @contact.name    bluebell
// @contact.email   support@bluebell.com
// @license.name    MIT
// @license.url     https://opensource.org/licenses/MIT
// @host            localhost:8084
// @BasePath        /api/v1
// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        Authorization
// @description                 Bearer <your-token>

package main

import (
	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	_ "bluebell/docs"
	"bluebell/logger"
	"bluebell/pkg/snowflake"
	"bluebell/router"
	"bluebell/settings"
	"bluebell/utils"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	//加载配置
	if err:=settings.Init();err!=nil{
		fmt.Printf("init settings failed,err:%v\n",err)
		return
	}
	//初始化日志
	if err:=logger.Init(settings.Conf.LogConfig,settings.Conf.Mode);err!=nil{
		fmt.Printf("init logger failed,err:%v\n",err)
		return
	}
	//初始化mysql链接
	if err:=mysql.Init(settings.Conf.MYSQLConfig);err!=nil{
		fmt.Printf("init mysql failed,err:%v\n",err)
		return
	}
	defer mysql.Close()

	//初始化redis链接
	if err:=redis.Init(settings.Conf.RedisConfig);err!=nil{
		fmt.Printf("init redis failed,err:%v\n",err)
		return
	}
	defer redis.Close()

	//初始化雪花算法
	if err:=snowflake.Init(settings.Conf.StartTime,settings.Conf.MachineID);err!=nil{
		fmt.Printf("init snowflake failed.err:%v\n",err)
		return
	}
	//初始化validator翻译器
	if err:=utils.InitTrans("zh");err!=nil{
		fmt.Printf("init validator trans failed,err:%v\n",err)
		return
	}
	//初始化路由
	r := router.SetupRouter(settings.Conf.Mode)

	//优雅关机与重启
	srv:=&http.Server{
		Addr: fmt.Sprintf(":%d",settings.Conf.Port),
		Handler:r,
	}

	go func(){
		if err:=srv.ListenAndServe();err!=nil&&err!=http.ErrServerClosed{
			log.Fatalf("listen:%s\n",err)
		}
	}()

	quit:=make(chan os.Signal,1)
	signal.Notify(quit,syscall.SIGINT,syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	if err:=srv.Shutdown(ctx);err!=nil{
		log.Fatal("Server Shutdown:",err)
	}
	log.Println("Server exiting")
}