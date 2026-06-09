package settings

import (
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var Conf =new(AppConfig)

type AppConfig struct{
	Name       string `mapstructure:"name"`
	Mode       string `mapstructure:"mode"`
	Version    string `mapstructure:"version"`
	Port       int    `mapstructure:"port"`
	StartTime  string `mapstructure:"start_time"`
	MachineID  int64    `mapstructure:"machine_id"`
	*LogConfig    `mapstructure:"log"`
	*MYSQLConfig  `mapstructure:"mysql"`
	*RedisConfig  `mapstructure:"redis"`
	*AuthConfig   `mapstructure:"auth"`
}

type LogConfig struct{
	Level string `mapstructure:"level"`
	Filename string `mapstructure:"filename"`
	MaxSize int `mapstructure:"max_size"`
	MaxAge int `mapstructure:"max_age"`
	MaxBackups int `mapstructure:"max_backups"`
}

type MYSQLConfig struct{
	Host         string `mapstructure:"host"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Dbname       string `mapstructure:"dbname"`
	Port         int    `mapstructure:"port"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct{
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type AuthConfig struct{
	JwtExpire int `mapstructure:"jwt_expire"`
}

func Init() error{
	viper.SetConfigFile("./settings/config.yaml")
	//viper.SetConfigName("config")
	//viper.SetConfigType("yaml")//从远程获取配置信息时
	//viper.AddConfigPath(".")
	err:=viper.ReadInConfig()
	if err!=nil{
		//读取配置信息失败
		fmt.Printf("读取配置信息失败:%v\n",err)
		return err
	}
	if err:=viper.Unmarshal(Conf);err!=nil{
		fmt.Printf("viper.Unmarshal failed :%v\n",err)
		return err
	}

	viper.WatchConfig()
	viper.OnConfigChange(func(in fsnotify.Event){
		fmt.Println("配置文件修改了...")
		if err:=viper.Unmarshal(Conf);err!=nil{
			fmt.Printf("viper.Unmarshal failed :%v\n",err)
			return
		}
	})
	return err
}