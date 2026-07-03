package common

import (
	"context"
	"log"
	"os"

	firebase "firebase.google.com/go"
	"github.com/cloudinary/cloudinary-go/v2"
	"google.golang.org/api/option"
)

var FirebaseApp *firebase.App
var CLD *cloudinary.Cloudinary

func InitFirebase() {

	cred := os.Getenv("FIREBASE_CREDENTIALS")

	var opt option.ClientOption

	if cred != "" {
		opt = option.WithCredentialsJSON([]byte(cred))
	} else {
		opt = option.WithCredentialsFile("config/firebaseconfig.json")
	}

	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("Firebase init error: %v", err)
	}

	FirebaseApp = app
	log.Println("Firebase initialized")
}

func InitCloudinary() {

	cld, err := cloudinary.NewFromParams(
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
		os.Getenv("CLOUDINARY_API_KEY"),
		os.Getenv("CLOUDINARY_API_SECRET"),
	)
	if err != nil {
		log.Fatalf("Cloudinary init error: %v", err)
	}

	CLD = cld
}
