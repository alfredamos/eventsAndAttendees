package main

import (
	"eventsAndAttendees/db"
	"eventsAndAttendees/initializers"
	"eventsAndAttendees/models"
	"log"
)

func main() {
	//----> Load environment variables
	if err := initializers.LoadEnvVariable(); err != nil {
		log.Fatal(err)
	}

	//----> Migrate the gorm models into mysql database.
	DB, err := db.ConnectDatabase()

	if err != nil {
		log.Fatal(err)
	}

	//----> Manually set up the join table for the User.Events association
	err = DB.SetupJoinTable(&models.User{}, "Events", &models.Attendee{})
	if err != nil {
		log.Fatal(err)
	}

	//----> Also set up for the Event.Users association for bidirectional use
	err = DB.SetupJoinTable(&models.Event{}, "Users", &models.Attendee{})
	if err != nil {
		log.Fatal(err)
	}

	//----> AutoMigrate all models, including the custom join table
	err = DB.AutoMigrate(&models.User{}, &models.Event{}, &models.Attendee{}, &models.Token{})

	if err != nil {
		log.Fatal(err)
	}

}
