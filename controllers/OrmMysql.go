package controllers

import (
	"classOne/models"
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/orm"
)

type OrmController struct {
	beego.Controller
}

func (this *OrmController) ShowMyOrm() {

	////1.获取连接对象
	//o := orm.NewOrm()
	////2.插入对象
	//user := User{}
	//user.Name = "李雷"
	//_, err := o.Insert(&user)
	//if err != nil {
	//	beego.Info("插入失败", err)
	//	return
	//
	//}
	//this.Ctx.WriteString("插入成功")

	//	查询
	//1.获取连接对象
	o := orm.NewOrm()
	//2.插入查询对象
	user := models.User{Id: 1}
	//3.执行查询操作
	err := o.Read(&user)
	if err != nil {
		beego.Info("查询失败")
		return
	}
	beego.Info(user.Name)
	this.Ctx.WriteString("查询成功")
}

func (this *OrmController) ShowInsert() {
	//1.获取连接对象
	o := orm.NewOrm()
	//2.插入对象
	user := models.User{}
	user.Name = "李雷"
	_, err := o.Insert(&user)
	if err != nil {
		beego.Info("插入失败", err)
		return

	}
	this.Ctx.WriteString("插入成功")

}

func (this *OrmController) ShowUpdate() {
	o := orm.NewOrm()
	user := models.User{Id: 1}
	err := o.Read(&user)
	if err != nil {
		beego.Info("查询数据错误")
		return
	}
	user.Name = "韩梅梅"
	_, err = o.Update(&user)
	if err != nil {
		beego.Info("更新数据错误")
		return
	}
	this.Ctx.WriteString("更新成功")
}
