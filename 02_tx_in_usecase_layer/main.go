package main

import (
	"database/sql"
	"log"

	_ "github.com/dimasyudhana/transaction-database/docs"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Discount Service API
// @version         1.0
// @description     API untuk konversi poin menjadi diskon
// @host            localhost:8080
// @BasePath        /
// @schemes         http
func main() {
	// Versi DSN string biasa
	// dsn := "host=localhost port=5432 user=postgres password=Peterzalai96 dbname=postgres sslmode=disable"

	// Versi URL DSN
	dsn := "postgres://postgres:Peterzalai96@localhost:5432/postgres?sslmode=disable&search_path=train"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := MigrateDatabase(db); err != nil {
		panic(err)
	}

	userRepository := NewUserRepository(db)
	discountRepository := NewDiscountRepository(db)
	auditLogRepository := NewAuditLogRepository(db)

	discountUsecase := NewDiscountUsecase(db, userRepository, discountRepository, auditLogRepository)
	discountHandler := NewDiscountHandler(discountUsecase)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.POST("/convert-points", discountHandler.ConvertPointsAsDiscount)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
