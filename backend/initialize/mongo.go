/*
@Time : 2023/4/2 23:56
@Author : yhb
@File : mongo
@Software: GoLand
*/
package initialize

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
)

func Mongo() {
	mongoDsn := global.GVA_CONFIG.Mongo.Dsn()
	fmt.Println(mongoDsn)
	clientOptions := options.Client().ApplyURI(mongoDsn)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		global.GVA_LOG.Error("mongo connect ping failed, err:", zap.Error(err))
	} else {
		global.GVA_MDB = client
	}
}
