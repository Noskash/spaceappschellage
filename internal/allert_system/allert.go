package allertsystem

import (
	"context"
	"fmt"
	"nasa/databases"
	"nasa/models"
	"time"

	"gopkg.in/gomail.v2"
)

func Send_allert_messages() error {
	db := databases.DB
	ctx := context.Background()
	rows, err := db.Query(ctx, `SELECT * FROM predictions WHERE data <= NOW()`)
	if err != nil {
		return err
	}

	for rows.Next() {
		var unit models.Prediction
		err = rows.Scan(&unit.Id, &unit.User_email, &unit.Title, &unit.Description, &unit.Date, &unit.Weather, &unit.Precent)
		if err != nil {
			return err
		}

		need_date := time.Now().Add(24 * time.Hour)
		if need_date.After(unit.Date) {
			fmt.Println(unit.Date)
			mail_meesage := fmt.Sprintf("Hello from NUSA\n Tommorow will happen event named as %s : %s , %s , %v", unit.Title, unit.Description, unit.Weather, unit.Precent)
			m := gomail.NewMessage()
			m.SetHeader("From", "app75490@gmail.com")
			m.SetHeader("To", unit.User_email)
			m.SetHeader("Subject", "App verification")
			m.SetBody("text/html", fmt.Sprintf(`<h1 class="header" style = "color:blue">%s</h1>`, mail_meesage))

			send := gomail.NewDialer("smtp.gmail.com", 587, "app75490@gmail.com", "znvh weto comb wkkd ")
			err = send.DialAndSend(m)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
