package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"log"
	"time"
)

type IWishlistRepository interface {
	Create(Obj *domain.WishlistPayload) (*domain.WishlistResponse, error)
	GetAllByUserId(UserId string) []domain.WishlistPayload
	Delete(Id string) (*domain.WishlistResponse, error)
}

type WishlistRepository struct{}

func (myRepo WishlistRepository) Create(Obj *domain.WishlistPayload) (*domain.WishlistResponse, error) {

	defer common.PanicRecovery("WishlistRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("WishlistRepository Create : DB Connection Error")

		return &domain.WishlistResponse{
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
			return &domain.WishlistResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.WishlistResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	err = myConn.QueryRow(context.Background(), `INSERT INTO commerce.wishlist(productid,
													   userid,
													   deleted,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4,$5)RETURNING id`,
		Obj.ProductId,
		Obj.UserId,
		0,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.WishlistResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.WishlistResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.WishlistResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo WishlistRepository) GetAllByUserId(UserId string) []domain.WishlistPayload {

	defer common.PanicRecovery("WishlistRepository", "GetAllByUserId")

	myResult := []domain.WishlistPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("WishlistRepository GetAllByUserId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("WishlistRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("WishlistRepository GetAllByUserId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 productid,
					 										 userid,
					 										 deleted,
					 										 createddate,
					 										 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.wishlist WHERE deleted = 0 AND userid = $1`, UserId)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("WishlistRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("WishlistRepository GetAllByUserId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.WishlistPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.ProductId,
			&myItem.UserId,
			&myItem.Deleted,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("WishlistRepository GetAllByUserId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("WishlistRepository GetAllByUserId : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo WishlistRepository) Delete(Id string) (*domain.WishlistResponse, error) {

	defer common.PanicRecovery("WishlistRepository", "Delete")

	myResult := domain.WishlistResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("WishlistRepository Delete : DB Connection Error")

		return &domain.WishlistResponse{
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
			return &domain.WishlistResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.WishlistResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("WishlistRepository Delete : DB Connection Error")
		return &domain.WishlistResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.wishlist SET deleted = 1,
													 						 modifieddate = $1,
													 						 modifiedtime = $2 
																			 WHERE id = $3`,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.WishlistResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete Wishlist",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.WishlistResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Wishlist not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("WishlistRepository Delete: Query Error", err)
		return &domain.WishlistResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.WishlistResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Wishlist deleted successfully",
	}, nil

}
