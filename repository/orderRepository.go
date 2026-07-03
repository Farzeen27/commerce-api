package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type IOrderRepository interface {
	Create(Obj *domain.OrderPayload) (*domain.OrderResponse, error)
	GetAllByUserId(UserId string) []domain.OrderPayload
	GetOrderItemsByOrderId(OrderId string) []domain.OrderItemPayload
	UpdateStatus(Status, PaymentStatus, RazorpayPaymentId, RazorpaySignature, RefundId, Id string, RefundAmount float64) (*domain.OrderResponse, error)
	GetById(Id string) (*domain.OrderPayload, error)
	UpdateDeliveryStatus(DeliveryStatus, TrackingNumber, CourierName, EstimatedDelivery, Id string) (*domain.OrderResponse, error)
}

type OrderRepository struct{}

func (myRepo OrderRepository) Create(Obj *domain.OrderPayload) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository Create : DB Connection Error")

		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Database Connection Failed",
		}, errors.New("database connection failed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.OrderResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	tx, err := myConn.Begin(ctx)
	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Begin Failed",
		}, err
	}

	err = tx.QueryRow(context.Background(), `INSERT INTO commerce.orderinfo(userid,
													   username,
													   email,
													   addressline1,
													   addressline2,
													   city,
													   state,
													   postalcode,
													   country,
													   paymentmethod,
													   paymentprovider,
													   paymentstatus,
													   subtotal,
													   tax,
													   shipping,
													   total,
													   currency,
													   cartid,
													   notes,
													   createddate,
													   createdtime,
													   status,
													   razorpayorderid,
													   phonenumber,
													   secondarynumber)
													   values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)RETURNING id`,
		Obj.UserId,
		Obj.UserName,
		Obj.Email,
		Obj.AddressLine1,
		Obj.AddressLine2,
		Obj.City,
		Obj.State,
		Obj.PostalCode,
		Obj.Country,
		Obj.PaymentMethod,
		Obj.PaymentProvider,
		Obj.PaymentStatus,
		Obj.Subtotal,
		Obj.Tax,
		Obj.Shipping,
		Obj.Total,
		Obj.Currency,
		Obj.CartId,
		Obj.Notes,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Status,
		Obj.RazorpayOrderId,
		Obj.PhoneNumber,
		Obj.SecondaryNumber).Scan(&Obj.Id)

	if err != nil {

		tx.Rollback(context.Background())

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.OrderResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, orderItem := range Obj.OrderItem {

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.orderitem(orderid,
									  productid,
									  variantid,
									  quantity,
									  unitprice,
									  linetotal)
									  values($1,$2,$3,$4,$5,$6)RETURNING id`,
			Obj.Id,
			orderItem.ProductId,
			orderItem.VariantId,
			orderItem.Quantity,
			orderItem.UnitPrice,
			orderItem.LineTotal)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.OrderResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.OrderResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return &domain.OrderResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Commit Failed",
		}, err
	}

	return &domain.OrderResponse{
		Id:              Obj.Id,
		Success:         true,
		Code:            200,
		RazorpayOrderId: Obj.RazorpayOrderId,
		Message:         "Create Successfully",
	}, nil
}

func (myRepo OrderRepository) GetAllByUserId(UserId string) []domain.OrderPayload {

	defer common.PanicRecovery("OrderRepository", "GetAllByUserId")

	myResult := []domain.OrderPayload{}
	conditions := []string{}
	args := []interface{}{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository GetAllByUserId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("OrderRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("OrderRepository GetAllByUserId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
					 userid,
					 username,
					 email,
					 addressline1,
					 addressline2,
					 city,
					 state,
					 postalcode,
					 country,
					 paymentmethod,
					 paymentprovider,
					 paymentstatus,
					 subtotal,
					 tax,
					 shipping,
					 total,
					 currency,
					 cartid,
					 notes,
					 createddate,
					 createdtime,
					 status,
					 phonenumber,
					 secondarynumber,
					 deliverystatus,
					 trackingnumber,
					 couriername,
					 estimateddelivery,
					 delivereddate,
					 deliveredtime
					 from commerce.orderinfo`

	conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)+1))
	args = append(args, common.CREATED)

	if UserId != "" {
		conditions = append(conditions, fmt.Sprintf("userid = $%d", len(args)+1))
		args = append(args, UserId)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	QRows, err := myConn.Query(context.Background(), query, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("OrderRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("OrderRepository GetAllByUserId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.OrderPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.UserId,
			&myItem.UserName,
			&myItem.Email,
			&myItem.AddressLine1,
			&myItem.AddressLine2,
			&myItem.City,
			&myItem.State,
			&myItem.PostalCode,
			&myItem.Country,
			&myItem.PaymentMethod,
			&myItem.PaymentProvider,
			&myItem.PaymentStatus,
			&myItem.Subtotal,
			&myItem.Tax,
			&myItem.Shipping,
			&myItem.Total,
			&myItem.Currency,
			&myItem.CartId,
			&myItem.Notes,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.Status,
			&myItem.PhoneNumber,
			&myItem.SecondaryNumber,
			&myItem.DeliveryStatus,
			&myItem.TrackingNumber,
			&myItem.CourierName,
			&myItem.EstimatedDelivery,
			&myItem.DeliveredDate,
			&myItem.DeliveredTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("OrderRepository GetAllByUserId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("OrderRepository GetAllByUserId : Error in Scan :", err)
				return myResult
			}
		}

		mDetail := myRepo.GetOrderItemsByOrderId(myItem.Id)
		myItem.OrderItem = mDetail

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo OrderRepository) GetOrderItemsByOrderId(OrderId string) []domain.OrderItemPayload {

	defer common.PanicRecovery("OrderRepository", "GetOrderItemsByOrderId")

	myResult := []domain.OrderItemPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository GetOrderItemsByOrderId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("OrderRepository GetOrderItemsByOrderId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("OrderRepository GetOrderItemsByOrderId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 orderid,
															 productid,
															 variantid,
															 quantity,
															 unitprice,
															 linetotal
					 										 from commerce.orderitem where orderid = $1`, OrderId)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("OrderRepository GetOrderItemsByOrderId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("OrderRepository GetOrderItemsByOrderId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.OrderItemPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.OrderId,
			&myItem.ProductId,
			&myItem.VariantId,
			&myItem.Quantity,
			&myItem.UnitPrice,
			&myItem.LineTotal)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("OrderRepository GetOrderItemsByOrderId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("OrderRepository GetOrderItemsByOrderId : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo OrderRepository) UpdateStatus(Status, PaymentStatus, RazorpayPaymentId, RazorpaySignature, RefundId, Id string, RefundAmount float64) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderRepository", "UpdateStatus")

	myResult := domain.OrderResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository UpdateStatus : DB Connection Error")

		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Database Connection Failed",
		}, errors.New("database connection failed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.OrderResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("OrderRepository UpdateStatus : DB Connection Error")
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	query := "UPDATE commerce.orderinfo SET status = $1"
	args := []interface{}{Status}
	argPos := 2

	if PaymentStatus != "" {
		query += ", paymentstatus = $" + strconv.Itoa(argPos)
		args = append(args, PaymentStatus)
		argPos++
	}

	if PaymentStatus != "" {
		query += ", razorpaypaymentid = $" + strconv.Itoa(argPos)
		args = append(args, RazorpayPaymentId)
		argPos++
	}

	if PaymentStatus != "" {
		query += ", razorpaysignature = $" + strconv.Itoa(argPos)
		args = append(args, RazorpaySignature)
		argPos++
	}

	if RefundAmount > 0 {
		query += ", refundamount = $" + strconv.Itoa(argPos)
		args = append(args, RefundAmount)
		argPos++
	}

	if RefundId != "" {
		query += ", refundid = $" + strconv.Itoa(argPos)
		args = append(args, RefundId)
		argPos++
	}

	query += " WHERE id = $" + strconv.Itoa(argPos)
	args = append(args, Id)

	txQuery, err := tx.Exec(ctx, query, args...)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to update orderstatus",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Order not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("OrderRepository UpdateStatus: Query Error", err)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.OrderResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Order status updated successfully",
	}, nil

}

func (myRepo OrderRepository) GetById(Id string) (*domain.OrderPayload, error) {

	defer common.PanicRecovery("OrderRepository", "GetById")

	var myResult domain.OrderPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository GetById : DB Connection Error")

		return &myResult, errors.New("database connection failed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		}

		return &myResult, errors.New("Failed to Acquire Connection")
	}

	defer myConn.Release()

	err = myConn.QueryRow(context.Background(), `SELECT id,
					 									userid,
					 									username,
					 									email,
					 									addressline1,
					 									addressline2,
					 									city,
					 									state,
					 									postalcode,
					 									country,
					 									paymentmethod,
					 									paymentprovider,
					 									paymentstatus,
					 									subtotal,
					 									tax,
					 									shipping,
					 									total,
					 									currency,
					 									cartid,
					 									notes,
					 									createddate,
					 									createdtime,
					 									status,
														phonenumber,
													    secondarynumber,
														deliverystatus,
					 									trackingnumber,
					 									couriername,
					 									estimateddelivery,
					 									delivereddate,
					 									deliveredtime,
														razorpayorderid,
														razorpaypaymentid
					 									from commerce.orderinfo WHERE id=$1 AND status=$2`, Id, common.CREATED).Scan(

		&myResult.Id,
		&myResult.UserId,
		&myResult.UserName,
		&myResult.Email,
		&myResult.AddressLine1,
		&myResult.AddressLine2,
		&myResult.City,
		&myResult.State,
		&myResult.PostalCode,
		&myResult.Country,
		&myResult.PaymentMethod,
		&myResult.PaymentProvider,
		&myResult.PaymentStatus,
		&myResult.Subtotal,
		&myResult.Tax,
		&myResult.Shipping,
		&myResult.Total,
		&myResult.Currency,
		&myResult.CartId,
		&myResult.Notes,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.Status,
		&myResult.PhoneNumber,
		&myResult.SecondaryNumber,
		&myResult.DeliveryStatus,
		&myResult.TrackingNumber,
		&myResult.CourierName,
		&myResult.EstimatedDelivery,
		&myResult.DeliveredDate,
		&myResult.DeliveredTime,
		&myResult.RazorpayOrderId,
		&myResult.RazorpayPaymentId)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	mDetail := myRepo.GetOrderItemsByOrderId(myResult.Id)
	myResult.OrderItem = mDetail

	return &myResult, nil

}

func (myRepo OrderRepository) UpdateDeliveryStatus(DeliveryStatus, TrackingNumber, CourierName, EstimatedDelivery, Id string) (*domain.OrderResponse, error) {

	defer common.PanicRecovery("OrderRepository", "UpdateDeliveryStatus")

	var query string
	var args []interface{}

	myResult := domain.OrderResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("OrderRepository UpdateDeliveryStatus : DB Connection Error")

		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Database Connection Failed",
		}, errors.New("database connection failed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.OrderResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("OrderRepository UpdateDeliveryStatus : DB Connection Error")
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	switch strings.ToUpper(DeliveryStatus) {

	case "SHIPPED":
		query = `UPDATE commerce.orderinfo 
             SET deliverystatus = $1,
                 trackingnumber = $2,
                 couriername = $3,
                 estimateddelivery = $4
             WHERE id = $5`

		args = []interface{}{
			DeliveryStatus,
			TrackingNumber,
			CourierName,
			EstimatedDelivery,
			Id,
		}

	case "DELIVERED":
		query = `UPDATE commerce.orderinfo 
             SET deliverystatus = $1,
                 delivereddate = $2,
                 deliveredtime = $3
             WHERE id = $4`

		args = []interface{}{
			DeliveryStatus,
			common.GetCurrentDate(),
			common.GetCurrentTime(),
			Id,
		}

	default:
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Invalid delivery status",
		}, errors.New("invalid delivery status")

	}

	txQuery, err := tx.Exec(context.Background(), query, args...)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to update delivery status",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Order not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("OrderRepository UpdateDeliveryStatus: Query Error", err)
		return &domain.OrderResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.OrderResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Delivery status updated successfully",
	}, nil

}
