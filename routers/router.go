package routers

import (
	"classOne/controllers"
	"github.com/astaxie/beego"
)

func init() {
	beego.Router("/", &controllers.MainController{})
	//beego.Router("/index/?:id", &controllers.IndexController{}, "get:ShowGet;post:Post") //指定路由
	//beego.Router("/index/*.*", &controllers.IndexController{}, "get:ShowGet;post:Post") //指定路由
	beego.Router("/index/*", &controllers.IndexController{}, "get:ShowGet;post:Post") //指定路由
	beego.Router("/mysql", &controllers.MysqlController{}, "get:ShowMysql")           //指定路由
	beego.Router("/orm", &controllers.OrmController{}, "get:ShowMyOrm")               //指定路由
	beego.Router("/insert", &controllers.OrmController{}, "get:ShowInsert")           //指定路由
	beego.Router("/update", &controllers.OrmController{}, "get:ShowUpdate")           //指定路由
}
