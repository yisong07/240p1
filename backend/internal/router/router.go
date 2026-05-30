package router

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/react-go-mvp/backend/internal/config"
	customMiddleware "github.com/react-go-mvp/backend/internal/middleware"
	"github.com/react-go-mvp/backend/internal/handler"
)

func Setup(cfg *config.Config) *echo.Echo {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	authMiddleware := customMiddleware.AuthMiddleware(cfg)
	hrdOnlyMiddleware := customMiddleware.HRDOnlyMiddleware()
	hrbpOrHrdMiddleware := customMiddleware.HRBPOrHRDMiddleware()

	api := e.Group("/api")

	authHandler := handler.NewAuthHandler()
	api.POST("/login", authHandler.Login)

	authRequired := api.Group("")
	authRequired.Use(authMiddleware)
	{
		authRequired.GET("/user/info", authHandler.GetUserInfo)

		deptHandler := handler.NewDepartmentHandler()
		authRequired.GET("/departments", deptHandler.List)
		authRequired.GET("/departments/:id", deptHandler.Get)

		hcHandler := handler.NewHeadcountHandler()
		authRequired.GET("/headcount/summary", hcHandler.GetSummary)
		authRequired.GET("/headcount/departments/:id", hcHandler.GetDepartmentDetail)
		authRequired.GET("/headcount/departments/:id/positions", hcHandler.GetDepartmentPositions)

		requestHandler := handler.NewHeadcountRequestHandler()
		hrbpGroup := authRequired.Group("")
		hrbpGroup.Use(hrbpOrHrdMiddleware)
		{
			hrbpGroup.POST("/headcount/requests", requestHandler.Create)
			hrbpGroup.GET("/headcount/requests/my", requestHandler.GetMyRequests)
			hrbpGroup.GET("/headcount/requests/:id", requestHandler.Get)
		}

		hrdGroup := authRequired.Group("")
		hrdGroup.Use(hrdOnlyMiddleware)
		{
			hrdGroup.GET("/headcount/requests", requestHandler.GetApprovalList)
			hrdGroup.POST("/headcount/requests/:id/approve", requestHandler.Approve)
			hrdGroup.POST("/headcount/requests/:id/reject", requestHandler.Reject)
			hrdGroup.POST("/headcount/requests/:id/release", requestHandler.Release)
		}

		logHandler := handler.NewAuditLogHandler()
		authRequired.GET("/audit-logs", logHandler.List)
	}

	return e
}
