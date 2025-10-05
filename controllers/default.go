package controllers

import (
	"github.com/astaxie/beego"
)

type MainController struct {
	beego.Controller
}

func (c *MainController) Get() {
	c.Data["Website"] = "beego.me"
	c.Data["Email"] = "astaxie@gmail.com"
	c.Data["test"] = "区块链"
	//c.TplName = "index.tpl"
	c.TplName = "test.html" //渲染
}

type IndexController struct {
	beego.Controller
}

func (this *IndexController) Post() {
	this.Data["test"] = "区块链一期最棒"
	this.TplName = "test.html"
}

func (this *IndexController) ShowGet() {
	path := this.GetString(":path")
	ext := this.GetString(":ext")
	splat := this.GetString(":splat")
	beego.Info("path=", path, "ext=", ext, "splat=", splat)

	this.Data["data"] = "这是get请求对应的方法"
	this.TplName = "test.html"

}
