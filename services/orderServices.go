package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/razorpay/razorpay-go"

	repos "commerce-api/repository"
)

type IOrderServices interface {
	Create(Obj *domain.OrderPayload) (*domain.OrderResponse, error)
	Delete(Id string) (*domain.OrderResponse, error)
	VerifyPayment(Obj *domain.VerifyOrderRequest) (*domain.OrderResponse, error)
	UpdateDeliveryStatus(Obj *domain.OrderRequest) (*domain.OrderResponse, error)
	Cancel(Obj *domain.OrderRequest) (*domain.OrderResponse, error)
	GetAllByUserId(UserId string) []domain.OrderPayload
}

type OrderServices struct {
	OrderRepo repos.IOrderRepository
}

func (myService *OrderServices) Create(Obj *domain.OrderPayload) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderServices", "Create")

	if strings.ToUpper(Obj.PaymentProvider) == "RAZORPAY" {

		client := razorpay.NewClient(
			os.Getenv("RAZORPAY_KEY_ID"),
			os.Getenv("RAZORPAY_KEY_SECRET"),
		)

		data := map[string]interface{}{
			"amount":   int(math.Round(Obj.Total * 100)),
			"currency": "INR",
			"receipt":  Obj.Id,
		}

		rzpOrder, err := client.Order.Create(data, nil)
		if err != nil {
			return nil, err
		}

		Obj.RazorpayOrderId = rzpOrder["id"].(string)
		Obj.PaymentStatus = common.PENDING
		Obj.Status = common.PENDING
	} else {
		Obj.PaymentStatus = common.NA
		Obj.Status = common.CREATED
	}

	mData, err := myService.OrderRepo.Create(Obj)
	if err != nil {
		return mData, err
	}

	if strings.ToUpper(Obj.PaymentProvider) != "RAZORPAY" {

		message := fmt.Sprintf(
			"🛒 New Order Received\n\n"+
				"👤 Customer: %s\n"+
				"🆔 Order ID: %s\n"+
				"📦 Items: %d\n"+
				"💰 Total: ₹%.2f\n",
			Obj.UserName,
			Obj.Id,
			len(Obj.OrderItem),
			Obj.Total)
		common.SendTelegramMessage(message)
	}

	return mData, nil

}

func (myService *OrderServices) GetAllByUserId(UserId string) []domain.OrderPayload {

	defer common.PanicRecovery("OrderServices", "GetAllByUserId")

	return myService.OrderRepo.GetAllByUserId(UserId)

}

func (myService *OrderServices) VerifyPayment(Obj *domain.VerifyOrderRequest) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderServices", "VerifyPayment")

	mVerify := common.VerifyRazorpaySignature(Obj.RazorpayOrderId, Obj.RazorpayPaymentId, Obj.RazorpaySignature)

	if !mVerify {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "Failed to verify payment signature",
		}, errors.New("Payment verification failed")
	}

	mUpdate, err := myService.OrderRepo.UpdateStatus(common.CREATED, common.PAID, Obj.RazorpayPaymentId, Obj.RazorpaySignature, "", Obj.Id, 0)

	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "Failed to update order",
		}, errors.New("Failed to update order")
	}

	mData, err := myService.OrderRepo.GetById(Obj.Id)

	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "No order found",
		}, errors.New("No order found")
	}

	message := fmt.Sprintf(
		"🛒 New Order Received\n\n"+
			"👤 Customer: %s\n"+
			"🆔 Order ID: %s\n"+
			"📦 Items: %d\n"+
			"💰 Total: ₹%.2f\n",
		mData.UserName,
		mData.Id,
		len(mData.OrderItem),
		mData.Total)
	common.SendTelegramMessage(message)

	return mUpdate, nil

}

func (myService *OrderServices) UpdateDeliveryStatus(Obj *domain.OrderRequest) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderServices", "UpdateStatus")

	_, err := myService.OrderRepo.GetById(Obj.Id)

	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "No order found",
		}, errors.New("No order found")
	}

	mData, err := myService.OrderRepo.UpdateDeliveryStatus(Obj.DeliveryStatus, Obj.TrackingNumber, Obj.CourierName, Obj.EstimatedDelivery, Obj.Id)

	if err == nil && Obj.DeliveryStatus == common.DELIVERED {
		_, err := myService.OrderRepo.UpdateStatus(common.COMPLETED, "", "", "", "", Obj.Id, 0)

		if err != nil {
			return &domain.OrderResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    401,
				Message: "Error in updating status",
			}, err
		}
	}

	return mData, err

}

func (myService *OrderServices) Cancel(Obj *domain.OrderRequest) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderServices", "Cancel")

	mData, err := myService.OrderRepo.GetById(Obj.Id)

	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "No order found",
		}, errors.New("No order found")
	}

	if mData.UserId != Obj.UserId {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    403,
			Message: "Forbidden: You do not own this order",
		}, errors.New("forbidden")
	}

	if mData.DeliveryStatus == common.SHIPPED || mData.DeliveryStatus == common.OUT_FOR_DELIVERY || mData.DeliveryStatus == common.DELIVERED {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "Order cannot be cancelled",
		}, errors.New("Order cannot be cancelled")
	}

	if mData.PaymentStatus != common.PAID {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "Order cannot be cancelled",
		}, errors.New("Order cannot be cancelled")
	}

	log.Println("RazorpayPaymentId :", mData.RazorpayPaymentId)

	refundID, refundAmount, err := common.RefundPayment(mData.RazorpayPaymentId)
	if err != nil {

		log.Println("Error in Razorpay :", err)
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: err.Error(),
		}, err
	}

	mRefundAmount := float64(refundAmount) / 100

	mRes, err := myService.OrderRepo.UpdateStatus(common.CANCELLED, common.REFUNDED, "", "", refundID, Obj.Id, mRefundAmount)

	if err != nil {
		log.Println("Error in updatestatus :", err)
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    401,
			Message: "Error in updating status",
		}, err
	}

	message := fmt.Sprintf(
		"❌ Order Cancelled\n\n"+
			"👤 Customer: %s\n"+
			"🆔 Order ID: %s\n"+
			"📦 Items: %d\n"+
			"💰 Total: ₹%.2f\n"+
			"💰 Refund Amount: ₹%.2f\n",
		mData.UserName,
		mData.Id,
		len(mData.OrderItem),
		mData.Total,
		mRefundAmount)
	common.SendTelegramMessage(message)

	return mRes, err

}
