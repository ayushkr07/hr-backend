package hrconfig

import (
	"hr-backend/app/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	v1 := r.Group("/go/api/hr-apis")

	{
		v1.GET("/v1/ping", controllers.Ping)
	}
}
