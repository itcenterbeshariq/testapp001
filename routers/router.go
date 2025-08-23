package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"testapp001/controllers"
)

func init() {
	beego.Router("/", &controllers.MainController{})
	beego.Router("/D", &controllers.MainController{}, "get:D")
}
