package server

import (
	"context"
	"fmt"
	"os"

	"github.com/SuliR123/budget-app/internal/handlers"
	budgetgroup "github.com/SuliR123/budget-app/internal/handlers/BudgetGroup"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateApp() {
	// Replace with your actual connection string from Supabase
	dbUrl := "postgres://postgres:[YOUR-PASSWORD]@aws-0-[REGION]"

	dbpool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer dbpool.Close()

	router := gin.Default()

	// Create all the routing groups:
	var routeGroups []handlers.RouteFN = []handlers.RouteFN{budgetgroup.Route}
	for _, fn := range routeGroups {
		fn(router)
	}

	router.Run("localhost:8080")
}
