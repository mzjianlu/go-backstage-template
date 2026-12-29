package handler

import (
	"github.com/mzjianlu/go-backstage-template/internal/handler/base"
	"github.com/mzjianlu/go-backstage-template/internal/handler/file"
	initapi "github.com/mzjianlu/go-backstage-template/internal/handler/init"
	"github.com/mzjianlu/go-backstage-template/internal/handler/loginLog"
	"github.com/mzjianlu/go-backstage-template/internal/handler/operationLog"
	"github.com/mzjianlu/go-backstage-template/internal/handler/role"
	"github.com/mzjianlu/go-backstage-template/internal/handler/user"
	"github.com/mzjianlu/go-backstage-template/internal/middleware"
	"github.com/mzjianlu/go-backstage-template/internal/svc"
	"github.com/mzjianlu/tangyuan/gs"
)

// RegisterHandlers 注册 HTTP 路由。公开和只登录的接口各用一个分组，其余按模块分组并挂 JWT、操作日志与 Casbin。
func RegisterHandlers(server *gs.Server, svctx *svc.ServiceContext) {
	public := server.Group("")
	public.POST("/init", initapi.CreateInitHandler(svctx))
	public.GET("/init/status", initapi.CheckInitStatusHandler(svctx))
	public.POST("/login", base.LoginHandler(svctx), gs.WithMiddleware(middleware.LoginLogMiddleware(svctx)))
	public.POST("/refresh/token", base.RefreshTokenHandler(svctx))

	authed := server.Group("", middleware.JwtMiddleware(svctx))
	authed.GET("/file/:name", file.GetFileHandler(svctx))
	authed.POST("/file/chunk", file.UploadChunkHandler(svctx))
	authed.GET("/file/chunk/:hash", file.GetChunkStatusHandler(svctx))
	authed.POST("/file/chunk/init", file.InitChunkHandler(svctx))
	authed.POST("/file/chunk/merge", file.MergeChunkHandler(svctx))
	authed.POST("/logout", base.LogoutHandler(svctx))
	authed.GET("/menu/tree", base.GetMenuTreeHandler(svctx))
	authed.GET("/user/current", user.GetCurrentUserHandler(svctx))
	authed.PUT("/user/password", user.UpdatePasswordHandler(svctx))
	authed.PUT("/user/profile", user.UpdateProfileHandler(svctx))

	loginLogs := server.Group("/loginLog", middleware.JwtMiddleware(svctx), middleware.OperationLogMiddleware(svctx), middleware.CasbinMiddleware(svctx))
	loginLogs.POST("/page", loginLog.GetLoginLogPageHandler(svctx))

	operationLogs := server.Group("/operationLog", middleware.JwtMiddleware(svctx), middleware.OperationLogMiddleware(svctx), middleware.CasbinMiddleware(svctx))
	operationLogs.POST("/page", operationLog.GetOperationLogPageHandler(svctx))

	roles := server.Group("/role", middleware.JwtMiddleware(svctx), middleware.OperationLogMiddleware(svctx), middleware.CasbinMiddleware(svctx))
	roles.DELETE("/", role.DeleteRoleHandler(svctx))
	roles.POST("/", role.CreateRoleHandler(svctx))
	roles.PUT("/", role.UpdateRoleHandler(svctx))
	roles.DELETE("/bulk", role.BulkDeleteRoleHandler(svctx))
	roles.POST("/disable", role.DisableRoleHandler(svctx))
	roles.POST("/enable", role.EnableRoleHandler(svctx))
	roles.PUT("/menu", role.UpdateRoleMenuHandler(svctx))
	roles.POST("/page", role.GetRolePageHandler(svctx))
	roles.GET("/selector", role.GetRoleSelectorHandler(svctx))

	users := server.Group("/user", middleware.JwtMiddleware(svctx), middleware.OperationLogMiddleware(svctx), middleware.CasbinMiddleware(svctx))
	users.DELETE("/", user.DeleteUserHandler(svctx))
	users.POST("/", user.CreateUserHandler(svctx))
	users.PUT("/", user.UpdateUserHandler(svctx))
	users.DELETE("/bulk", user.BulkDeleteUserHandler(svctx))
	users.POST("/disable", user.DisableUserHandler(svctx))
	users.POST("/enable", user.EnableUserHandler(svctx))
	users.POST("/page", user.GetUserPageHandler(svctx))
}
