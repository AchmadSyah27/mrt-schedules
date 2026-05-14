package main

import (
	"mrt-schedules/modules/station"

	"github.com/gin-gonic/gin"
)

func main() {
	InitiateRouter()
}

// jika di dto.go sudah buat structure, lanjut buat routing untuk akses API yang kita buat
func InitiateRouter() {
	var (
		router = gin.Default()
		api    = router.Group("/v1/api")
	)

	station.Initiate(api)

	router.Run(":8080")
}
