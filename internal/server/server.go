package server

import (
	"go-crud/internal/config"
	"go-crud/internal/database"
	"go-crud/internal/domain/audience"
	"go-crud/internal/domain/chart"
	"go-crud/internal/domain/favourite"
	"go-crud/internal/domain/insight"
	"go-crud/internal/domain/user"
	"go-crud/internal/utils"
	"net/http"
)

func wireDependencies(cfg config.Config) (*RouterDependencies, error) {
	jwtAuth := utils.NewJWTAuth(cfg.JWTSecretKey)
	passwordHasher := utils.NewHasher(cfg.HashingSalt)
	db := database.NewIMDatabase()

	if cfg.Environment == "dev" {
		database.IMpopulateStorageForDevEnv(db, passwordHasher)
	}

	// Users
	userRepository := user.NewInMemoryDBUserRepository(db)
	userService := user.NewUserService(
		user.ServiceDependencies{
			GenerateToken:  utils.NewJWTokenIssuer(jwtAuth),
			UserRepository: &userRepository,
			PasswordHasher: passwordHasher,
		},
	)

	userLoginHandler := user.UserLoginHandler(
		user.UserLoginDependencies{
			UserService: &userService,
		},
	)

	// Favourites
	chartRepository := chart.NewInMemoryDBChartRepository(db)
	insightRepository := insight.NewInMemoryDBInsightRepository(db)
	audienceRepository := audience.NewInMemoryDBAudienceRepository(db)
	favouriteRepository := favourite.NewInMemoryDBFavouriteRepository(db)

	favouriteService := favourite.NewFavouriteService(
		favourite.FavouriteServiceDependencies{
			ChartRepository:     chartRepository,
			InsightRepository:   insightRepository,
			AudienceRepository:  audienceRepository,
			FavouriteRepository: favouriteRepository,
		},
	)

	getFavouritesHandler := favourite.GetFavouritesHandler(
		favourite.GetFavouritesHandlerDependencies{
			FavouriteService: &favouriteService,
		},
	)

	createFavouriteHandler := favourite.CreateFavouriteHandler(
		favourite.CreateFavouriteHandlerDependencies{
			FavouriteService: &favouriteService,
		},
	)

	updateFavouriteHandler := favourite.UpdateFavouriteHandler(
		favourite.UpdateFavouriteHandlerDependencies{
			FavouriteService: &favouriteService,
		},
	)

	deleteFavouriteHandler := favourite.DeleteFavouriteHandler(
		favourite.DeleteFavouriteHandlerDependencies{
			FavouriteService: &favouriteService,
		},
	)

	// Routing
	routerDependencies := RouterDependencies{
		JWTAuth:                jwtAuth,
		UserLoginHandler:       userLoginHandler,
		GetFavouritesHandler:   getFavouritesHandler,
		CreateFavouriteHandler: createFavouriteHandler,
		UpdateFavouriteHandler: updateFavouriteHandler,
		DeleteFavouriteHandler: deleteFavouriteHandler,
	}

	return &routerDependencies, nil
}

func StartServer() {
	cfg := config.NewConfig()

	dependencies, _ := wireDependencies(*cfg)

	router := SetupRouter(*dependencies)

	http.ListenAndServe(":3008", router)
}
