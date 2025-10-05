package predictions

import (
	"context"
	"nasa/databases"
	"nasa/models"
	"time"
)

func Create_prediction(prediction models.New_prediction) error {
	db := databases.DB
	ctx := context.Background()
	layout := "2006-01-02 15:04"
	data, err := time.Parse(layout, prediction.Date)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `INSERT INTO predictions(user_mail , title , description , data , weather , precent) VALUES ($1  , $2 , $3 , $4 , $5 , $6)`,
		prediction.User_email, prediction.Title, prediction.Description, data, prediction.Weather, prediction.Precent)

	if err != nil {
		return err
	}

	return nil
}

func Delete_prediction(id int) error {
	db := databases.DB
	ctx := context.Background()

	_, err := db.Exec(ctx, `DELETE FROM predictions WHERE id = $1`, id)

	if err != nil {
		return err
	}

	return nil
}

func View_user_predictions(user_mail string) (models.View_Predictions, error) {
	db := databases.DB
	ctx := context.Background()

	query, err := db.Query(ctx, `SELECT * FROM predictions WHERE user_mail = $1`, user_mail)
	var response models.View_Predictions

	if err != nil {
		return response, err
	}

	for query.Next() {
		var prediction models.Prediction
		err = query.Scan(&prediction.Id, &prediction.User_email, &prediction.Title, &prediction.Description, &prediction.Date, &prediction.Weather, &prediction.Precent)
		if err != nil {
			return response, err
		}
		response.Predictions = append(response.Predictions, prediction)
	}

	err = db.QueryRow(ctx, `SELECT login FROM users WHERE email = $1`, user_mail).Scan(&response.Login)
	if err != nil {
		return response, err
	}

	return response, nil
}

func View_prediction_by_id(id int) (models.Prediction, error) {
	db := databases.DB
	ctx := context.Background()
	var prediction models.Prediction

	err := db.QueryRow(ctx, `SELECT * FROM predictions WHERE id = $1`, id).
		Scan(&prediction.Id, &prediction.User_email, &prediction.Title, &prediction.Description, &prediction.Date, &prediction.Weather, &prediction.Precent)

	return prediction, err
}
