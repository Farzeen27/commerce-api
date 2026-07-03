package scheduler

import (
	"commerce-api/common"
	"commerce-api/domain"
	"commerce-api/services"
	"log"
	"strconv"

	"github.com/robfig/cron/v3"
)

func StartScheduler() {

	c := cron.New()

	_, err := c.AddFunc("0 9 * * *", func() {
		log.Println("Running low stock check...")
		mProducts := services.IProductServices(&services.ProductServices{}).GetAll(domain.ProductRequest{})

		for _, product := range mProducts {

			if product.Variants == nil {

				if product.TotalStock <= product.StockThreshold {
					common.SendTelegramMessage("Product " + product.Name + " is low on stock. Total Stock: " + strconv.Itoa(product.TotalStock) + ", Threshold: " + strconv.Itoa(product.StockThreshold))
				}

			} else {
				for _, variant := range product.Variants {
					if variant.Stock <= variant.StockThreshold {
						common.SendTelegramMessage("Variant " + variant.VariantName + " of Product " + product.Name + " is low on stock. Stock: " + strconv.Itoa(variant.Stock) + ", Threshold: " + strconv.Itoa(variant.StockThreshold))
					}
				}

			}
		}

	})

	if err != nil {
		log.Println("Cron error:", err)
		return
	}

	c.Start()
	log.Println("Scheduler started...")
}
