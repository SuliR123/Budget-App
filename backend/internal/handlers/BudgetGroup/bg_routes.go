package budgetgroup

import "github.com/gin-gonic/gin"

func Route(app *gin.Engine) {
	app.Group("/api/v1/budget-group")
}
