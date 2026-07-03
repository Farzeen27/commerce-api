package common

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/razorpay/razorpay-go"
)

func GetCurrentDate() string {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	now := time.Now().In(loc)
	return now.Format("2006-01-02")
}

func GetCurrentTime() string {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	now := time.Now().In(loc)
	return now.Format("15:04:05")
}

// func SendPushNotification(token, title, body string) error {

// 	client, err := FirebaseApp.Messaging(context.Background())
// 	if err != nil {
// 		log.Println("FCM client error:", err)
// 		return err
// 	}

// 	msg := &messaging.Message{
// 		Token: token,
// 		Notification: &messaging.Notification{
// 			Title: title,
// 			Body:  body,
// 		},
// 	}

// 	_, err = client.Send(context.Background(), msg)

// 	if err != nil {
// 		log.Println("FCM send error:", err)
// 		return err
// 	} else {

// 		log.Println("Notification sent successfully")
// 	}

// 	return nil
// }

func ExtractPublicID(url string) string {
	parts := strings.Split(url, "/upload/")
	if len(parts) < 2 {
		return ""
	}

	path := parts[1]

	if idx := strings.Index(path, "/v"); idx != -1 {
		path = path[idx+1:]
	}

	if strings.HasPrefix(path, "v") {
		if idx := strings.Index(path, "/"); idx != -1 {
			path = path[idx+1:]
		}
	}

	if qIdx := strings.Index(path, "?"); qIdx != -1 {
		path = path[:qIdx]
	}

	if dot := strings.LastIndex(path, "."); dot != -1 {
		path = path[:dot]
	}

	return path
}

func DeleteAsset(publicID string, resourceType string) error {
	log.Printf("Deleting %s: %s", resourceType, publicID)

	if resourceType == "" {
		resourceType = "image"
	}

	resp, err := CLD.Upload.Destroy(
		context.Background(),
		uploader.DestroyParams{
			PublicID:     publicID,
			ResourceType: resourceType, // image, video, raw
		},
	)

	if err != nil {
		log.Printf("Cloudinary delete error: %v", err)
		return err
	}

	log.Printf("Cloudinary delete response: %+v", resp)
	return nil
}

func VerifyToken(app *firebase.App, idToken string) (*auth.Token, error) {
	client, err := app.Auth(context.Background())
	if err != nil {
		return nil, err
	}

	token, err := client.VerifyIDToken(context.Background(), idToken)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func SendTelegramMessage(message string) error {

	token := os.Getenv("TELEGRAM_BOT_TOKEN")

	url := fmt.Sprintf(
		"https://api.telegram.org/bot%s/sendMessage",
		token,
	)

	chatID := os.Getenv("TELEGRAM_BOT_CHATID")

	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    message,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func VerifyRazorpaySignature(orderID, paymentID, signature string) bool {

	secret := os.Getenv("RAZORPAY_KEY_SECRET")

	data := orderID + "|" + paymentID

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return expectedSignature == signature
}

func RefundPayment(paymentID string) (string, int, error) {

	client := razorpay.NewClient(
		os.Getenv("RAZORPAY_KEY_ID"),
		os.Getenv("RAZORPAY_KEY_SECRET"),
	)

	payment, err := client.Payment.Fetch(paymentID, nil, nil)
	if err != nil {
		return "", 0, err
	}

	if payment["status"] != "captured" {
		return "", 0, errors.New("payment not captured")
	}

	paid := int(math.Round(payment["amount"].(float64)))

	fee := 0
	if payment["fee"] != nil {
		fee = int(math.Round(payment["fee"].(float64)))
	}

	log.Println("paid :", paid)
	log.Println("fee :", fee)

	refundAmount := paid - fee

	if refundAmount <= 0 || refundAmount > paid {
		return "", 0, errors.New("invalid refund amount")
	}

	data := map[string]interface{}{
		"speed": "normal",
	}

	refund, err := client.Payment.Refund(
		paymentID,
		refundAmount,
		data,
		nil,
	)
	if err != nil {
		return "", 0, err
	}

	refundID := refund["id"].(string)

	return refundID, refundAmount, nil
}
