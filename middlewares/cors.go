package middlewares

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware configures CORS from the CORS_ORIGINS environment variable.
func CORSMiddleware() gin.HandlerFunc {
	return cors.New(CORSConfig(os.Getenv("CORS_ORIGINS")))
}

// CORSConfig builds the CORS policy for a comma-separated origin list.
//
//   - empty or "*": any origin may call the API, but credentials (cookies,
//     HTTP auth) are NOT allowed. The API authenticates with bearer tokens
//     in the Authorization header, which this still permits. Allowing
//     credentials together with a wildcard origin is invalid per the CORS
//     spec and would be unsafe if cookies were ever used.
//   - explicit list (e.g. "https://app.example.com,https://admin.example.com"):
//     only those origins, with credentials allowed.
func CORSConfig(origins string) cors.Config {
	config := cors.DefaultConfig()
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

	var list []string
	for _, o := range strings.Split(origins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			list = append(list, o)
		}
	}

	if len(list) == 0 || (len(list) == 1 && list[0] == "*") {
		config.AllowAllOrigins = true
		config.AllowCredentials = false
		return config
	}

	config.AllowOrigins = list
	config.AllowCredentials = true
	return config
}
