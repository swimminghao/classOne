package controllers

import (
	"database/sql"
	"github.com/astaxie/beego"
	_ "github.com/go-sql-driver/mysql"
)

type MysqlController struct {
	beego.Controller
}

//1.打开数据库
//2.操作数据库
//3.关闭数据库
func (this *MysqlController) ShowMysql() {
	//1.驱动名称，
	//2.连接字符串，mysql -uroot -p123456
	//3.
	conn, err := sql.Open("mysql", "root:q123q123@tcp(127.0.0.1:3306)/class1?charset=utf8")
	if err != nil {
		beego.Info("连接错误", err)
		return
	}

	defer conn.Close()
	_, err = conn.Exec("create table userInfo(id int, name varchar(11))")
	if err != nil {
		beego.Info("创建表错误", err)
		this.Data["errmsg"] = "404错误"
		this.TplName = "err.html"
	}
	conn.Exec("insert userInfo(id,name)values (?,?)", 1)
	if err != nil {
		beego.Info("插入失败")
		return
	}
	rows, err := conn.Query("select id from userInfo")
	var id int
	for rows.Next() {
		rows.Scan(&id)
		beego.Info(id)
	}
	this.Ctx.WriteString("插入成功")

}
