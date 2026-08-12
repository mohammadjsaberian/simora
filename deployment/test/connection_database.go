package main

import (
	"simora/internal/user/application/register"
	"simora/internal/user/config"
	"simora/internal/user/repository/psql"
	rolerepo "simora/internal/user/repository/psql/role"
	tenantrepo "simora/internal/user/repository/psql/tenant"
	userrepo "simora/internal/user/repository/psql/user"

	roleservice "simora/internal/user/service/role"
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"

	"simora/pkg/hasher"
)

//import (
//	"simora/internal/user/config"
//	"simora/internal/user/repository/psql"
//	"log"
//)
//
//func main() {
//	cfg := config.Load("env/user.yml")
//
//	db := psql.New(cfg.User.DB.PostgreSQL)
//
//	log.Println("DB connected:", db.Conn().Stats())
//}

func main() {
	cfg := config.Load("env/user.yml")

	db := psql.New(cfg.User.DB.PostgreSQL)

	tenantRepo := tenantrepo.New(db)
	roleRepo := rolerepo.New(db)
	userRepo := userrepo.New(db)

	tenantService := tenantservice.New(tenantRepo)
	roleService := roleservice.New(roleRepo)
	userService := userservice.New(
		userRepo,
		hasher.New(),
	)

	txManager := psql.NewTxManager(db)

	registerUC := register.New(
		userService,
		tenantService,
		roleService,
		txManager,
	)
}
