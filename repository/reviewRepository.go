package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"log"
	"time"
)

type IReviewRepository interface {
	Create(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error)
	Update(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error)
	GetAll(ProductId string) []domain.ReviewPayload
	Delete(Id string) (*domain.ReviewResponse, error)
	GetById(Id string) (*domain.ReviewPayload, error)
}

type ReviewRepository struct{}

func (myRepo ReviewRepository) Create(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ReviewRepository Create : DB Connection Error")

		return &domain.ReviewResponse{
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
			return &domain.ReviewResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	if Obj.ImageURL == nil {
		Obj.ImageURL = append(Obj.ImageURL, "")
	}

	err = myConn.QueryRow(context.Background(), `INSERT INTO commerce.review(productid,
													   userid,
													   username,
													   rating,
													   title,
													   review,
													   imageurl,
													   deleted,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)RETURNING id`,
		Obj.ProductId,
		Obj.UserId,
		Obj.UserName,
		Obj.Rating,
		Obj.Title,
		Obj.Review,
		Obj.ImageURL,
		0,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.ReviewResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.ReviewResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo ReviewRepository) Update(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewRepository", "Update")

	myResult := domain.ReviewResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ReviewRepository Update : DB Connection Error")

		return &domain.ReviewResponse{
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
			return &domain.ReviewResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("ReviewRepository Update : DB Connection Error")
		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	if Obj.ImageURL == nil {
		Obj.ImageURL = append(Obj.ImageURL, "")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.review SET productid		= $1,
													   					   userid			= $2,
													   					   username			= $3,
													   					   rating			= $4,
													   					   title			= $5,
													   					   review			= $6,
													   					   imageurl			= $7,
													   					   deleted			= $8,
													   					   modifieddate     = $9,
													   					   modifiedtime     = $10
																		   WHERE id         = $11`,
		Obj.ProductId,
		Obj.UserId,
		Obj.UserName,
		Obj.Rating,
		Obj.Title,
		Obj.Review,
		Obj.ImageURL,
		0,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update review",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Review not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("ReviewRepository Update: Query Error", err)
		return &domain.ReviewResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.ReviewResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Review details updated successfully",
	}, nil

}

func (myRepo ReviewRepository) GetAll(ProductId string) []domain.ReviewPayload {

	defer common.PanicRecovery("ReviewRepository", "GetAll")

	var Condition string

	myResult := []domain.ReviewPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ReviewRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ReviewRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("ReviewRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 productid,
													   		 userid,
													   		 username,
													   		 rating,
															 title,
													   		 review,
													   		 imageurl,
													   		 deleted,
													   		 createddate,
													   		 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.review WHERE deleted = 0 `+Condition)

	if ProductId != "" {
		Condition = " AND productid = '" + ProductId + "'"
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ReviewRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("ReviewRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.ReviewPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.ProductId,
			&myItem.UserId,
			&myItem.UserName,
			&myItem.Rating,
			&myItem.Title,
			&myItem.Review,
			&myItem.ImageURL,
			&myItem.Deleted,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("ReviewRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("ReviewRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo ReviewRepository) Delete(Id string) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewRepository", "Delete")

	myResult := domain.ReviewResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ReviewRepository Delete : DB Connection Error")

		return &domain.ReviewResponse{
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
			return &domain.ReviewResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ReviewResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("ReviewRepository Delete : DB Connection Error")
		return &domain.ReviewResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.review SET deleted = 1,
													 						 modifieddate = $1,
													 						 modifiedtime = $2 
																			 WHERE id = $3`,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.ReviewResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete Review",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.ReviewResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Review not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("ReviewRepository Delete: Query Error", err)
		return &domain.ReviewResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.ReviewResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Review deleted successfully",
	}, nil

}

func (myRepo ReviewRepository) GetById(Id string) (*domain.ReviewPayload, error) {

	defer common.PanicRecovery("ReviewRepository", "GetById")

	var myResult domain.ReviewPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ReviewRepository GetById : DB Connection Error")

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
					 							        productid,
												        userid,
												        username,
												        rating,
												        title,
												        review,
												        imageurl,
												        deleted,
												        createddate,
												        createdtime,
					 							        modifieddate,
					 							        modifiedtime
					 							        from commerce.review WHERE deleted = 0 AND id = $1`, Id).Scan(

		&myResult.Id,
		&myResult.ProductId,
		&myResult.UserId,
		&myResult.UserName,
		&myResult.Rating,
		&myResult.Title,
		&myResult.Review,
		&myResult.ImageURL,
		&myResult.Deleted,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.ModifiedDate,
		&myResult.ModifiedTime)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	return &myResult, nil

}
