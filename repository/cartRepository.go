package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

type ICartRepository interface {
	Create(Obj *domain.CartPayload) (*domain.CartResponse, error)
	Update(Obj *domain.CartPayload) (*domain.CartResponse, error)
	GetAllByUserId(UserId string) []domain.CartPayload
	GetCartItemsByCartId(CartId string) []domain.CartItemPayload
}

type CartRepository struct{}

func (myRepo CartRepository) Create(Obj *domain.CartPayload) (*domain.CartResponse, error) {

	defer common.PanicRecovery("CartRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CartRepository Create : DB Connection Error")

		return &domain.CartResponse{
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
			return &domain.CartResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	tx, err := myConn.Begin(ctx)
	if err != nil {
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Begin Failed",
		}, err
	}

	err = tx.QueryRow(context.Background(), `INSERT INTO commerce.cartinfo(userid,
													   createddate,
													   createdtime)
													   values($1,$2,$3)RETURNING id`,
		Obj.UserId,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		tx.Rollback(context.Background())

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.CartResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, cartItem := range Obj.CartItem {

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.cartitem(cartid,
									  productid,
									  variantid,
									  quantity,
									  price)
									  values($1,$2,$3,$4,$5)RETURNING id`,
			Obj.Id,
			cartItem.ProductId,
			cartItem.VariantId,
			cartItem.Quantity,
			cartItem.Price)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.CartResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.CartResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Commit Failed",
		}, err
	}

	return &domain.CartResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo CartRepository) Update(Obj *domain.CartPayload) (*domain.CartResponse, error) {

	defer common.PanicRecovery("CartRepository", "Update")

	myResult := domain.CartResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CartRepository Update : DB Connection Error")

		return &domain.CartResponse{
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
			return &domain.CartResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("CartRepository Update : DB Connection Error")
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.cartinfo SET userid 		= $1,																			 
																			 modifieddate	= $2,
																			 modifiedtime 	= $3
																			 WHERE id 		= $4`,
		Obj.UserId,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update cart",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Cart not found",
		}, errors.New("no rows affected")
	}

	_, Err := tx.Exec(context.Background(), `DELETE FROM commerce.cartitem WHERE cartid = $1`, Obj.Id)

	if Err != nil {
		tx.Rollback(context.Background())
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, cartItem := range Obj.CartItem {

		_, err = tx.Exec(context.Background(), `INSERT INTO commerce.cartitem(cartid,
									  productid,
									  variantid,
									  quantity,
									  price)
									  values($1,$2,$3,$4,$5)RETURNING id`,
			Obj.Id,
			cartItem.ProductId,
			cartItem.VariantId,
			cartItem.Quantity,
			cartItem.Price)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.CartResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.CartResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("CartRepository Update: Query Error", err)
		return &domain.CartResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.CartResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Cart details updated successfully",
	}, nil

}

func (myRepo CartRepository) GetAllByUserId(UserId string) []domain.CartPayload {

	defer common.PanicRecovery("CartRepository", "GetAllByUserId")

	myResult := []domain.CartPayload{}
	conditions := []string{}
	args := []interface{}{}
	i := 1

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CartRepository GetAllByUserId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CartRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("CartRepository GetAllByUserId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
					 userid,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime
					 from commerce.cartinfo`

	if UserId != "" {
		conditions = append(conditions,
			fmt.Sprintf("(userid = $%d)", i),
		)
		args = append(args, UserId)
		i++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	QRows, err := myConn.Query(context.Background(), query, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CartRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("CartRepository GetAllByUserId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.CartPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.UserId,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("CartRepository GetAllByUserId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("CartRepository GetAllByUserId : Error in Scan :", err)
				return myResult
			}
		}

		mDetail := myRepo.GetCartItemsByCartId(myItem.Id)
		myItem.CartItem = mDetail

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo CartRepository) GetCartItemsByCartId(CartId string) []domain.CartItemPayload {

	defer common.PanicRecovery("CartRepository", "GetCartItemsByCartId")

	myResult := []domain.CartItemPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CartRepository GetCartItemsByCartId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CartRepository GetCartItemsByCartId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("CartRepository GetCartItemsByCartId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 cartid,
															 productid,
															 variantid,
															 quantity,
															 price
					 										 from commerce.cartitem where cartid = $1`, CartId)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CartRepository GetCartItemsByCartId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("CartRepository GetCartItemsByCartId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.CartItemPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.CartId,
			&myItem.ProductId,
			&myItem.VariantId,
			&myItem.Quantity,
			&myItem.Price)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("CartRepository GetCartItemsByCartId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("CartRepository GetCartItemsByCartId : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}
