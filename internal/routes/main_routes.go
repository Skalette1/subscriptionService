package routes

import (
	swaggerFiles "github.com/swaggo/files"
	"github.com/swaggo/swag/example/basic/docs"
)

func InitRouter() *gin.Engine {
	r := gin.Default()

	docs.SwaggerInfo.BasePath = "/"
	r.Get("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return r
}
