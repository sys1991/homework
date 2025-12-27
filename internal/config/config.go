package config

type Config struct {
	App   AppConfig   `yaml:"app"`
	MySQL MySQLConfig `yaml:"mysql"`
	Log   LogConfig   `yaml:"log"`
}

type AppConfig struct {
	Name string `yaml:"name"`
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
}

type MySQLConfig struct {
	DSN string `yaml:"dsn"`
}

type LogConfig struct {
	Level string `yaml:"level"`
}

//
//// 初始化数据库
//type DatabaseConfig struct {
//	DSN string
//}
//
//var DbConf = DatabaseConfig{}
//
//// 实例化viper
//var Conf = viper.New()
//
//// 初始化配置
//func InitConfig() {
//	Conf.SetConfigName("config")
//	Conf.SetConfigType("yaml")
//	Conf.AddConfigPath("configs")
//	if err := Conf.ReadInConfig(); err != nil {
//		log.Fatal("读取配置文件失败", err)
//	}
//	DbConf = DatabaseConfig{
//		DSN: Conf.GetString("database.dsn"), //从config.yaml中读取数据库配置
//	}
//}
