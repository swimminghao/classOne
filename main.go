package main

import (
	_ "classOne/models" //调用后面执行包里面的init函数
	_ "classOne/routers"
	"github.com/astaxie/beego"
)

func main() {
	//beego.SetStaticPath()
	beego.Run()
}
