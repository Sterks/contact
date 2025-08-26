package main

import (
	"contact/internal/app"
	"log"

	_ "contact/docs"
)

// @title Contact API
// @version 1.0
// @description A RESTful API for managing contacts with OData-like query capabilities
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8001
// @BasePath /
// @schemes http https

// @tag.name contacts
// @tag.description Operations about contacts

const configsDir = "configs"

func main() {
	if err := app.Run(configsDir); err != nil {
		log.Fatalln(err)
	}
}
