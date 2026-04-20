package main

import (
	"fmt"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	monitormiddleware "github.com/gofiber/contrib/monitor"
	"github.com/gofiber/fiber/v3"
	corsmiddleware "github.com/gofiber/fiber/v3/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	recovermiddleware "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/google/logger"
	_ "github.com/miqdadyyy/gorago/docs/http"

	httpmiddleware "github.com/miqdadyyy/gorago/internal/middleware/http"
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
)

// @title           Monogo API
// @version         1.0
// @description     This is the API documentation for the Monogo service.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath  /
func main() {
	fatalChan := make(chan error)
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}
	cfg := config.GetConfig(environment)

	//log.InitLogger(cfg, []constant.ContextKey{constant.ContextRequestUUID, constant.ContextRequestStartTime})

	app := fiber.New(fiber.Config{
		AppName:   "Default Example Go Project App",
		BodyLimit: 10 * 1024 * 1024,
	})
	app.Use(recovermiddleware.New())
	app.Use(httpmiddleware.RequestMetaMiddleware())
	app.Use(corsmiddleware.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format:        "${ip} ${status} - ${method} - ${path}\n",
		TimeFormat:    time.RFC3339,
		TimeZone:      "Asia/Jakarta",
		DisableColors: true,
		Stream:        io.Discard,
		Done: func(c fiber.Ctx, logString []byte) {
			httpLogger := log.WithContext(c.Context())
			httpLogger.Info(string(logString))
		},
	}))

	if cfg.HttpApp.Debug {
		app.Get("/debug/metrics", monitormiddleware.New())
	}

	if cfg.HttpApp.EnableDocs {
		app.Get("/docs/*", scalar.New())
	}

	if cfg.HttpApp.EnableWeb {
		app.Get("/web/*", static.New("./web/dist"))
	}

	// Initialize all routes
	InitializeRoutes(app)

	// Listen for application
	err := app.Listen(fmt.Sprintf("%s:%d", cfg.HttpApp.Host, cfg.HttpApp.Port))
	if err != nil {
		fatalChan <- err
	}

	// Graceful shutdown
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)
	select {
	case <-term:
		logger.Error("SigTerm Detected")
	case err := <-fatalChan:
		logger.Error("Failed to run application", err.Error())
	}
}
