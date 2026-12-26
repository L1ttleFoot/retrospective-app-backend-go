package core_init_features

import (
	repository_pool "golang-clean-server/internal/core/repository/pool"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	admin_repository "golang-clean-server/internal/features/admin/repository"
	admin_service "golang-clean-server/internal/features/admin/service"
	admin_transport "golang-clean-server/internal/features/admin/transport"
)

func InitAdmin(
	pool *repository_pool.ConnectionPool,
	tokenManager *core_service_tokens.Tokens,
) *admin_transport.AdminHandler {

	adminRepository := admin_repository.NewAdminRepository(pool)
	adminService := admin_service.NewAdminService(adminRepository)
	adminTransport := admin_transport.NewAdminHandler(adminService, tokenManager)

	return adminTransport
}
