package predictions

import (
	"encoding/json"
	"fmt"
	"nasa/models"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Create_prediction_handler(c echo.Context) error {
	var prediction models.New_prediction
	err := json.NewDecoder(c.Request().Body).Decode(&prediction)

	if err != nil {
		http.Error(c.Response(), "Неправильный json", http.StatusBadRequest)
		return nil
	}

	err = Create_prediction(prediction)
	if err != nil {
		http.Error(c.Response(), "Ошибка сервера", http.StatusInternalServerError)
		fmt.Println(err)
		return nil
	}

	return nil
}

func Delete_prediction_handler(c echo.Context) error {
	var id models.Index
	err := json.NewDecoder(c.Request().Body).Decode(&id)
	if err != nil {
		http.Error(c.Response(), "Неправильный json", http.StatusBadRequest)
		return nil
	}

	err = Delete_prediction(id.Id)
	if err != nil {
		http.Error(c.Response(), "Ошибка сервера", http.StatusInternalServerError)
		return nil
	}

	return nil
}

func View_user_predictions_handler(c echo.Context) error {
	var user_mail models.Row
	err := json.NewDecoder(c.Request().Body).Decode(&user_mail)
	if err != nil {
		http.Error(c.Response(), "Неправильный json", http.StatusBadRequest)
		return nil
	}

	response, err := View_user_predictions(user_mail.Mail)
	if err != nil {
		http.Error(c.Response(), "Ошибка сервера", http.StatusInternalServerError)
		return nil
	}

	c.Response().Header().Set("Content-Type", "application/json")
	json.NewEncoder(c.Response()).Encode(response)
	return nil
}

func View_prediction_by_id_handler(c echo.Context) error {
	var id models.Index
	err := json.NewDecoder(c.Request().Body).Decode(&id)
	if err != nil {
		http.Error(c.Response(), "Неправильный json", http.StatusBadRequest)
		return nil
	}

	response, err := View_prediction_by_id(id.Id)
	if err != nil {
		http.Error(c.Response(), "Ошибка сервера", http.StatusInternalServerError)
		return nil
	}

	c.Response().Header().Set("Content-Type", "application/json")
	json.NewEncoder(c.Response()).Encode(response)
	return nil
}
