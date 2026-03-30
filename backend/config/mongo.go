/*
@Time : 2023/4/2 23:57
@Author : yhb
@File : mongo
@Software: GoLand
*/
package config

type Mongo struct {
	Host     string `mapstructure:"path" json:"path" yaml:"path"`
	Port     string `mapstructure:"port" json:"port" yaml:"port"`
	Password string `mapstructure:"password" json:"password" yaml:"password"`
	Username string `mapstructure:"username" json:"username" yaml:"username"`
	Db       string `mapstructure:"db" json:"db" yaml:"db"`
}

func (m Mongo) Dsn() string {
	return "mongodb://" + m.Username + ":" + m.Password + "@" + m.Host + ":" + m.Port + "/" + m.Db
}
