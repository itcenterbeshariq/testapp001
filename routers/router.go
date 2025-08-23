package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"testapp001/controllers"
)

func init() {
	beego.Router("/", &controllers.MainController{})

	beego.Router("/n", &controllers.MainController{}, "get:N")

	beego.Router("/", &controllers.MainController{})

	beego.Router("/m", &controllers.MainController{}, "get:M")

	beego.Router("/a", &controllers.MainController{}, "get:A")
}
