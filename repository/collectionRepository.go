package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"log"
	"time"
)

type ICollectionRepository interface {
	Create(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error)
	Update(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error)
	GetAll() []domain.CollectionPayload
	Delete(Id string) (*domain.CollectionResponse, error)
	GetById(Id string) (*domain.CollectionPayload, error)
}

type CollectionRepository struct{}

func (myRepo CollectionRepository) Create(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CollectionRepository Create : DB Connection Error")

		return &domain.CollectionResponse{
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
			return &domain.CollectionResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	tx, err := myConn.Begin(ctx)
	if err != nil {
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Begin Failed",
		}, err
	}

	err = tx.QueryRow(context.Background(), `INSERT INTO commerce.collection(name,
													   imageurl,
													   deleted,
													   tagline,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4,$5,$6)RETURNING id`,
		Obj.Name,
		Obj.ImageURL,
		Obj.Deleted,
		Obj.Tagline,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		tx.Rollback(context.Background())

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.CollectionResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Commit Failed",
		}, err
	}

	return &domain.CollectionResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo CollectionRepository) Update(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionRepository", "Update")

	myResult := domain.CollectionResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CollectionRepository Update : DB Connection Error")

		return &domain.CollectionResponse{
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
			return &domain.CollectionResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("CollectionRepository Update : DB Connection Error")
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.collection SET name 				= $1,
													   							imageurl         	= $2,
																				tagline				= $3,
													   							modifieddate 		= $4,
													   							modifiedtime 		= $5
																				WHERE id 			= $6`,
		Obj.Name,
		Obj.ImageURL,
		Obj.Tagline,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update collection",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Product not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("CollectionRepository Update: Query Error", err)
		return &domain.CollectionResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.CollectionResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Collection details updated successfully",
	}, nil

}

func (myRepo CollectionRepository) GetAll() []domain.CollectionPayload {

	defer common.PanicRecovery("CollectionRepository", "GetAll")

	myResult := []domain.CollectionPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CollectionRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CollectionRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("CollectionRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
													   		 name,
													   		 imageurl,
															 deleted,
															 tagline,
					 										 createddate,
					 										 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.collection WHERE deleted = 0`)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CollectionRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("CollectionRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.CollectionPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.Name,
			&myItem.ImageURL,
			&myItem.Deleted,
			&myItem.Tagline,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("CollectionRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("CollectionRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo CollectionRepository) Delete(Id string) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionRepository", "Delete")

	myResult := domain.CollectionResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CollectionRepository Delete : DB Connection Error")

		return &domain.CollectionResponse{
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
			return &domain.CollectionResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CollectionResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("CollectionRepository Delete : DB Connection Error")
		return &domain.CollectionResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.collection SET deleted = 1,
													 						 	modifieddate = $1,
													 						 	modifiedtime = $2 
																			 	WHERE id = $3`,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.CollectionResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete Collection",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.CollectionResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Collection not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("CollectionRepository Delete: Query Error", err)
		return &domain.CollectionResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.CollectionResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Collection deleted successfully",
	}, nil

}

func (mRepo CollectionRepository) GetById(Id string) (*domain.CollectionPayload, error) {

	defer common.PanicRecovery("CollectionRepository", "GetById")

	var myResult domain.CollectionPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CollectionRepository GetById : DB Connection Error")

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
													    name,
													    imageurl,
													    deleted,
													    tagline,
					 								    createddate,
					 								    createdtime,
					 								    modifieddate,
					 								    modifiedtime
					 								    from commerce.collection WHERE deleted = 0 AND id=$1`, Id).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.ImageURL,
		&myResult.Deleted,
		&myResult.Tagline,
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
