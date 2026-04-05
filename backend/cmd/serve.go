package cmd

import (
	"log"

	"personal-blog/article"
	"personal-blog/config"
	"personal-blog/repo"
	"personal-blog/rest"
	articleHandler "personal-blog/rest/handlers/article"
	authHandler "personal-blog/rest/handlers/auth"
)

func Serve() {
	// 0. Load Config
	cnf := config.GetConfig()

	// 1. Storage
	articleRepo, err := repo.NewFileSystemArticleRepository(cnf.DataDir)
	if err != nil {
		log.Fatal("failed to initialize repository: ", err)
	}

	// 2. Services
	articleService := article.NewService(articleRepo)

	// 3. Handlers
	artHandler := articleHandler.NewHandler(articleService)
	autHandler := authHandler.NewHandler(cnf)

	// 4. Server Start
	server := rest.NewServer(
		cnf,
		artHandler,
		autHandler,
	)
	server.Start()
}
