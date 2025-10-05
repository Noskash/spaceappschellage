package main

import (
	"nasa/databases"
	allertsystem "nasa/internal/allert_system"
	"nasa/internal/auth"
	"nasa/internal/predictions"
	"time"

	"github.com/labstack/echo/v4"
	mw "github.com/labstack/echo/v4/middleware"
)

func main() {

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				allertsystem.Send_allert_messages()
			}
		}
	}()

	databases.Init()
	r := echo.New()
	r.Use(mw.Logger())
	r.Use(mw.CORSWithConfig(mw.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders: []string{"Content-Type", "session_id"},
	}))

	r.POST("/auth/sign-up", auth.Sign_up_handler)
	r.POST("/auth/confirm-email", auth.Confirm_email_handler)
	r.POST("/auth/sign-in", auth.Sign_in_handler)
	r.POST("/auth/sign-out", auth.Sign_out_handler)
	r.POST("/predictions/create", predictions.Create_prediction_handler)
	r.DELETE("/predictions/delete", predictions.Delete_prediction_handler)
	r.POST("/predictions/view-by-mail", predictions.View_user_predictions_handler)
	r.POST("/predictions/view-by-id", predictions.View_prediction_by_id_handler)

	r.Logger.Fatal(r.Start("172.31.11.241:8080"))
}
