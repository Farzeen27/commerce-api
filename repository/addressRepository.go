package repos

import (
	"commerce-api/common"
	"commerce-api/domain"
	"context"
	"errors"
	"log"
	"time"
)

type IAddressRepository interface {
	Create(Obj *domain.AddressPayload) (*domain.AddressResponse, error)
	Update(Obj *domain.AddressPayload) (*domain.AddressResponse, error)
	GetAllByUserId(UserId string) []domain.AddressPayload
	Delete(Id string) (*domain.AddressResponse, error)
	GetPrimary(UserId string) (*domain.AddressPayload, error)
	UpdatePrimary(Primary int, Id string) (*domain.AddressResponse, error)
	GetbyId(Id string) (*domain.AddressPayload, error)
}

type AddressRepository struct{}

func (myRepo AddressRepository) Create(Obj *domain.AddressPayload) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository Create : DB Connection Error")

		return &domain.AddressResponse{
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
			return &domain.AddressResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	err = myConn.QueryRow(context.Background(), `INSERT INTO commerce.addressinfo(userid,
													   label,
													   addressline1,
													   addressline2,
													   city,
													   state,
													   postalcode,
													   country,
													   deleted,
													   isprimary,
													   phonenumber,
													   secondarynumber,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)RETURNING id`,
		Obj.UserId,
		Obj.Label,
		Obj.AddressLine1,
		Obj.AddressLine2,
		Obj.City,
		Obj.State,
		Obj.PostalCode,
		Obj.Country,
		0,
		Obj.Primary,
		Obj.PhoneNumber,
		Obj.SecondaryNumber,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.AddressResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.AddressResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo AddressRepository) Update(Obj *domain.AddressPayload) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressRepository", "Update")

	myResult := domain.AddressResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository Update : DB Connection Error")

		return &domain.AddressResponse{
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
			return &domain.AddressResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("AddressRepository Update : DB Connection Error")
		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.addressinfo SET label 			 = $1,
																				addressline1     = $2,
																			    addressline2     = $3,
																			    city 			 = $4,
																			    state 			 = $5,
																			    postalcode 		 = $6,
																			    country 		 = $7,
																				isprimary		 = $8,
																				phonenumber		 = $9,
																				secondarynumber  = $10,
																			    modifieddate 	 = $11,
																			    modifiedtime  	 = $12
																			    WHERE id 		 = $13`,
		Obj.Label,
		Obj.AddressLine1,
		Obj.AddressLine2,
		Obj.City,
		Obj.State,
		Obj.PostalCode,
		Obj.Country,
		Obj.Primary,
		Obj.PhoneNumber,
		Obj.SecondaryNumber,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update customer",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Address not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("AddressRepository Update: Query Error", err)
		return &domain.AddressResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.AddressResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Address updated successfully",
	}, nil

}

func (myRepo AddressRepository) GetAllByUserId(UserId string) []domain.AddressPayload {

	defer common.PanicRecovery("AddressRepository", "GetAllByUserId")

	myResult := []domain.AddressPayload{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository GetAllByUserId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("AddressRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("AddressRepository GetAllByUserId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
															 userid,
					 										 label,
					 										 addressline1,
					 										 addressline2,
					 										 city,
					 										 state,
					 										 postalcode,
					 										 country,
					 										 deleted,
															 isprimary,
															 phonenumber,
															 secondarynumber,
					 										 createddate,
					 										 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.addressinfo WHERE deleted = 0 AND userid = $1`, UserId)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("AddressRepository GetAllByUserId : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("AddressRepository GetAllByUserId : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.AddressPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.UserId,
			&myItem.Label,
			&myItem.AddressLine1,
			&myItem.AddressLine2,
			&myItem.City,
			&myItem.State,
			&myItem.PostalCode,
			&myItem.Country,
			&myItem.Deleted,
			&myItem.Primary,
			&myItem.PhoneNumber,
			&myItem.SecondaryNumber,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("AddressRepository GetAllByUserId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("AddressRepository GetAllByUserId : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo AddressRepository) Delete(Id string) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressRepository", "Delete")

	myResult := domain.AddressResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository Delete : DB Connection Error")

		return &domain.AddressResponse{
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
			return &domain.AddressResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("AddressRepository Delete : DB Connection Error")
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.addressinfo SET deleted = 1,
													 						 modifieddate = $1,
													 						 modifiedtime = $2 
																			 WHERE id = $3`,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete Address",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Address not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("AddressRepository Delete: Query Error", err)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.AddressResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Address deleted successfully",
	}, nil

}

func (mRepo AddressRepository) GetPrimary(UserId string) (*domain.AddressPayload, error) {

	defer common.PanicRecovery("AddressRepository", "GetPrimary")

	var myResult domain.AddressPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository GetPrimary : DB Connection Error")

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
					 										 label,
					 										 addressline1,
					 										 addressline2,
					 										 city,
					 										 state,
					 										 postalcode,
					 										 country,
					 										 deleted,
															 isprimary,
															 phonenumber,
															 secondarynumber,
					 										 createddate,
					 										 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.addressinfo WHERE deleted = 0 AND userid = $1 AND isprimary=1`, UserId).Scan(

		&myResult.Id,
		&myResult.UserId,
		&myResult.Label,
		&myResult.AddressLine1,
		&myResult.AddressLine2,
		&myResult.City,
		&myResult.State,
		&myResult.PostalCode,
		&myResult.Country,
		&myResult.Deleted,
		&myResult.Primary,
		&myResult.PhoneNumber,
		&myResult.SecondaryNumber,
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

func (myRepo AddressRepository) UpdatePrimary(Primary int, Id string) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressRepository", "UpdatePrimary")

	myResult := domain.AddressResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository UpdatePrimary : DB Connection Error")

		return &domain.AddressResponse{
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
			return &domain.AddressResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("AddressRepository UpdatePrimary : DB Connection Error")
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.addressinfo SET isprimary	= $1
																			   WHERE id = $2`,
		Primary,
		Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to update orderstatus",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Address not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("AddressRepository UpdatePrimary: Query Error", err)
		return &domain.AddressResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.AddressResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Address status updated successfully",
	}, nil

}

func (mRepo AddressRepository) GetbyId(Id string) (*domain.AddressPayload, error) {

	defer common.PanicRecovery("AddressRepository", "GetbyId")

	var myResult domain.AddressPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("AddressRepository GetbyId : DB Connection Error")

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
					 										 label,
					 										 addressline1,
					 										 addressline2,
					 										 city,
					 										 state,
					 										 postalcode,
					 										 country,
					 										 deleted,
															 isprimary,
															 phonenumber,
															 secondarynumber,
					 										 createddate,
					 										 createdtime,
					 										 modifieddate,
					 										 modifiedtime
					 										 from commerce.addressinfo WHERE deleted = 0 AND id = $1`, Id).Scan(

		&myResult.Id,
		&myResult.UserId,
		&myResult.Label,
		&myResult.AddressLine1,
		&myResult.AddressLine2,
		&myResult.City,
		&myResult.State,
		&myResult.PostalCode,
		&myResult.Country,
		&myResult.Deleted,
		&myResult.Primary,
		&myResult.PhoneNumber,
		&myResult.SecondaryNumber,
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
