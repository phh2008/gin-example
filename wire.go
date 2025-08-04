//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"com.example/example/app"
	"com.example/example/dao"
	"com.example/example/pkg"
	"com.example/example/pkg/config"
	"com.example/example/service"
	"com.example/example/web/controller"
	"com.example/example/web/middleware"
	"com.example/example/web/router"
	"github.com/google/wire"
)

func BuildServer(conf *config.Config) *app.Server {
	wire.Build(
		pkg.ProviderSet,
		dao.ProviderSet,
		service.ProviderSet,
		controller.ProviderSet,
		middleware.ProviderSet,
		router.ProviderSet,
		app.ServerSet,
	)
	return new(app.Server)
}
