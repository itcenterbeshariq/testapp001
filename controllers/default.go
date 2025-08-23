package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
)

type MainController struct {
	beego.Controller
}

func (c *MainController) Get() {
	c.Data["Website"] = "beego.vip"
	c.Data["Email"] = "astaxie@gmail.com"
	c.TplName = "index.tpl"
}

func (c *MainController) N() {
	c.TplName = "nurbek.html"
}

func (c *MainController) M() {
	c.TplName = "m.html"
}
func (c *MainController) A() {
	c.TplName = "App.html"
}
