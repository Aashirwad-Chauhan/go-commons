package usageDal

import (
	"log"

	"github.com/Aashirwad-Chauhan/go-commons/config"
)

func GetWebBuffer() uint32 {
	webBuffer := config.AppConfig.SourceWebBuffer
	log.Printf("Retrieved Web Buffers value from config: %d", webBuffer)
	return webBuffer
}
