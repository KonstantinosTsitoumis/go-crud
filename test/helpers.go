package test

import (
	"go-crud/internal/database"
	"go-crud/internal/domain/audience"
	"go-crud/internal/domain/chart"
	"go-crud/internal/domain/favourite"
	"go-crud/internal/domain/insight"
	"go-crud/internal/domain/user"
	"go-crud/internal/server"
	"go-crud/internal/utils"
	"net/http/httptest"
)

func StartServer() (*httptest.Server, string) {
	jwtAuth := utils.NewJWTAuth("test-secret")
	passwordHasher := utils.NewHasher("test-secret")
	db := database.NewIMDatabase()
	tokenIssuer := utils.NewJWTokenIssuer(jwtAuth)

	database.IMpopulateStorageForDevEnv(db, passwordHasher)

	// Users
	userRepository := user.NewInMemoryDBUserRepository(db)
	userService := user.NewUserService(user.ServiceDependencies{
		GenerateToken:  tokenIssuer,
		UserRepository: &userRepository,
		PasswordHasher: passwordHasher,
	})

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

	favouriteService := favourite.NewFavouriteService(favourite.FavouriteServiceDependencies{
		ChartRepository:     chartRepository,
		InsightRepository:   insightRepository,
		AudienceRepository:  audienceRepository,
		FavouriteRepository: favouriteRepository,
	})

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
	routerDependencies := server.RouterDependencies{
		JWTAuth:                jwtAuth,
		UserLoginHandler:       userLoginHandler,
		GetFavouritesHandler:   getFavouritesHandler,
		CreateFavouriteHandler: createFavouriteHandler,
		UpdateFavouriteHandler: updateFavouriteHandler,
		DeleteFavouriteHandler: deleteFavouriteHandler,
	}

	router := server.SetupRouter(routerDependencies)

	server := httptest.NewServer(router)

	token, _, _ := tokenIssuer(
		map[string]any{
			"sub": "a3973a1c-a77b-4a04-a296-ddec19034419",
		},
	)
	return server, token
}
