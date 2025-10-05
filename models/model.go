package models

import (
	"github.com/astaxie/beego/orm"
	_ "github.com/go-sql-driver/mysql"
)

//1.放结构体（表设计）
//2.放初始化语句
func init() {
	//1.连接数据库 必须有一个default
	orm.RegisterDataBase("default", "mysql", "root:q123q123@tcp(10.211.55.4:3306)/class1?charset=utf8")
	//2.注册表
	orm.RegisterModel(new(User))
	//3.生成表
	orm.RunSyncdb("default", false, true)

}
