// supaya saling terkoneksi antara main.go dengan dto.go, kita buatkan koneksinya di file ini
package station

import "github.com/gin-gonic/gin"

func Initiate(router *gin.RouterGroup) {
	stationService := NewService()

	station := router.Group("/station")
	station.GET("", func(c *gin.Context) {
		//code service-nya disini
		GetAllStation(c, stationService)
	})
}

func GetAllStation() (c *gin.Context, service Service) {
	//code service-nya disini
	data, err := service.GetAllStation()
	if err != nil {
		//handle error
	}

	//balikin response
}
