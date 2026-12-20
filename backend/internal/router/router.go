package router

import (
	"backend/internal/authz"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/pkg/jwt"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	AuthHandler     *handler.AuthHandler
	UserHandler     *handler.UserHandler
	RBACHandler     *handler.RBACHandler
	DormHandler     *handler.DormHandler
	ContractHandler *handler.ContractHandler
	BillingHandler  *handler.BillingHandler
	UserRepository  repository.UserRepository
	RBAC            *service.RBACService
	Permissions     *middleware.PermissionRegistry
	JWTService      *jwt.Service
	CORS            gin.HandlerFunc
	ValidateOrigin  gin.HandlerFunc
}

// SetupRouter registers every protected route with an explicit permission.
// The returned registry is attached to Handler.Permissions for startup
// validation by RBACService.ValidateRoutePermissions.
func SetupRouter(r *gin.Engine, h *Handler) {
	r.Use(h.CORS)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	if h.Permissions == nil {
		h.Permissions = middleware.NewPermissionRegistry()
	}
	perm := func(code string) gin.HandlerFunc {
		return middleware.RequirePermission(h.RBAC, h.Permissions, code)
	}
	authRequired := middleware.AuthRequired(h.JWTService)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.AuthHandler.Register)
			auth.POST("/login", h.AuthHandler.Login)
			auth.POST("/refresh", h.ValidateOrigin, h.AuthHandler.Refresh)
			auth.POST("/logout", middleware.OptionalAuth(h.JWTService), h.AuthHandler.Logout)
			auth.GET("/me", authRequired, h.AuthHandler.Me)
		}

		me := api.Group("/me")
		me.Use(authRequired)
		{
			me.GET("", h.AuthHandler.Me)
			me.PATCH("", perm(authz.AccountProfileUpdate), h.UserHandler.UpdateMe)
			me.POST("/password", perm(authz.AccountPasswordChange), h.UserHandler.ChangePassword)
			me.GET("/contract", perm(authz.TenantContractRead), h.ContractHandler.MyContract)
			me.GET("/bills", perm(authz.TenantBillsRead), h.BillingHandler.MyBills)
			me.GET("/bills/:id", perm(authz.TenantBillsRead), h.BillingHandler.MyBill)
			me.POST("/bills/:id/slip", perm(authz.TenantBillsSubmitSlip), h.BillingHandler.SubmitSlip)
			me.GET("/bills/:id/slip/file", perm(authz.TenantSlipsReadOwn), h.BillingHandler.MySlipFile)
		}

		users := api.Group("/users")
		users.Use(authRequired)
		{
			users.GET("", perm(authz.UsersRead), h.UserHandler.GetUsers)
			users.POST("", perm(authz.UsersCreate), h.UserHandler.CreateUser)
			users.GET("/:id", perm(authz.UsersRead), h.UserHandler.GetUser)
			users.PATCH("/:id", perm(authz.UsersUpdate), h.UserHandler.UpdateUser)
			users.POST("/:id/deactivate", perm(authz.UsersSetStatus), h.UserHandler.DeactivateUser)
			users.POST("/:id/activate", perm(authz.UsersSetStatus), h.UserHandler.ActivateUser)
			users.POST("/:id/reset-password", perm(authz.UsersResetPassword), h.UserHandler.ResetPassword)
			users.PUT("/:id/roles", perm(authz.RolesManage), h.RBACHandler.AssignRoles)
		}

		api.GET("/permissions", authRequired, perm(authz.RolesRead), h.RBACHandler.ListPermissions)
		roles := api.Group("/roles")
		roles.Use(authRequired)
		{
			roles.GET("", perm(authz.RolesRead), h.RBACHandler.ListRoles)
			roles.POST("", perm(authz.RolesManage), h.RBACHandler.CreateRole)
			roles.PATCH("/:id", perm(authz.RolesManage), h.RBACHandler.UpdateRole)
			roles.DELETE("/:id", perm(authz.RolesManage), h.RBACHandler.DeleteRole)
		}

		dorms := api.Group("/dorms")
		dorms.Use(authRequired)
		{
			dorms.GET("", perm(authz.DormRead), h.DormHandler.ListDorms)
			dorms.POST("", perm(authz.DormCreate), h.DormHandler.CreateDorm)
			dorms.GET("/:dormId", perm(authz.DormRead), h.DormHandler.GetDorm)
			dorms.PATCH("/:dormId", perm(authz.DormUpdate), h.DormHandler.UpdateDorm)
			dorms.GET("/:dormId/settings", perm(authz.DormRead), h.DormHandler.GetSettings)
			dorms.PUT("/:dormId/settings", perm(authz.DormUpdate), h.DormHandler.UpdateSettings)
			dorms.GET("/:dormId/buildings", perm(authz.PropertiesRead), h.DormHandler.ListBuildings)
			dorms.POST("/:dormId/buildings", perm(authz.PropertiesManage), h.DormHandler.CreateBuilding)
			dorms.PATCH("/:dormId/buildings/:id", perm(authz.PropertiesManage), h.DormHandler.UpdateBuilding)
			dorms.DELETE("/:dormId/buildings/:id", perm(authz.PropertiesManage), h.DormHandler.DeleteBuilding)
			dorms.GET("/:dormId/rooms", perm(authz.PropertiesRead), h.DormHandler.ListRooms)
			dorms.POST("/:dormId/rooms", perm(authz.PropertiesManage), h.DormHandler.CreateRoom)
			dorms.GET("/:dormId/rooms/:id", perm(authz.PropertiesRead), h.DormHandler.GetRoom)
			dorms.PATCH("/:dormId/rooms/:id", perm(authz.PropertiesManage), h.DormHandler.UpdateRoom)
			dorms.DELETE("/:dormId/rooms/:id", perm(authz.PropertiesManage), h.DormHandler.DeleteRoom)
			dorms.GET("/:dormId/contracts", perm(authz.ContractsRead), h.ContractHandler.ListContracts)
			dorms.POST("/:dormId/contracts", perm(authz.ContractsManage), h.ContractHandler.CreateContract)
			dorms.GET("/:dormId/contracts/:id", perm(authz.ContractsRead), h.ContractHandler.GetContract)
			dorms.PATCH("/:dormId/contracts/:id", perm(authz.ContractsManage), h.ContractHandler.UpdateContract)
			dorms.POST("/:dormId/contracts/:id/end", perm(authz.ContractsManage), h.ContractHandler.EndContract)
			dorms.GET("/:dormId/meters", perm(authz.MetersRead), h.BillingHandler.MeterStatus)
			dorms.POST("/:dormId/meters", perm(authz.MetersManage), h.BillingHandler.SaveMeters)
			dorms.POST("/:dormId/bills", perm(authz.BillsIssue), h.BillingHandler.IssueBills)
			dorms.GET("/:dormId/bills", perm(authz.BillsRead), h.BillingHandler.ListBills)
			dorms.GET("/:dormId/slips", perm(authz.SlipsRead), h.BillingHandler.ListSlips)
			dorms.PATCH("/:dormId/slips/:id", perm(authz.SlipsReview), h.BillingHandler.ReviewSlip)
			dorms.GET("/:dormId/slips/:id/file", perm(authz.SlipsRead), h.BillingHandler.SlipFile)
		}
	}
}
