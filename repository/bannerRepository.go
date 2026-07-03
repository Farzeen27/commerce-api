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

type IBannerRepository interface {
	Create(Obj *domain.BannerPayload) (*domain.BannerResponse, error)
	Update(Obj *domain.BannerPayload) (*domain.BannerResponse, error)
	GetAll(Title string) []domain.BannerPayload
	Delete(Id string) (*domain.BannerResponse, error)
	GetById(Id string) (*domain.BannerPayload, error)
	GetAllDetailByBannerId(mReq domain.BannerRequest) []domain.BannerDetails
}

type BannerRepository struct{}

func (myRepo BannerRepository) Create(Obj *domain.BannerPayload) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository Create : DB Connection Error")

		return &domain.BannerResponse{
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
			return &domain.BannerResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	tx, err := myConn.Begin(ctx)
	if err != nil {
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Begin Failed",
		}, err
	}

	err = tx.QueryRow(context.Background(), `INSERT INTO commerce.banner(title,
													   deleted,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4)RETURNING id`,
		Obj.Title,
		0,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		tx.Rollback(context.Background())

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.BannerResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, b := range Obj.BannerDetails {

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.bannerdetails(bannerid,
									  url,
									  redirecturl,
									  type,
									  movingtext)
									  values($1,$2,$3,$4,$5)RETURNING id`,
			Obj.Id,
			b.URL,
			b.RedirectURL,
			b.Type,
			b.MovingText)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.BannerResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.BannerResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Commit Failed",
		}, err
	}

	return &domain.BannerResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo BannerRepository) Update(Obj *domain.BannerPayload) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerRepository", "Update")

	myResult := domain.BannerResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository Update : DB Connection Error")

		return &domain.BannerResponse{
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
			return &domain.BannerResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("BannerRepository Update : DB Connection Error")
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.banner SET title				= $1,
													   					   modifieddate 		= $2,
													   					   modifiedtime 		= $3
																		   WHERE id 			= $4`,
		Obj.Title,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update banner",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Banner not found",
		}, errors.New("no rows affected")
	}

	_, Err := tx.Exec(context.Background(), `DELETE FROM commerce.bannerdetails WHERE bannerid = $1`, Obj.Id)

	if Err != nil {
		tx.Rollback(context.Background())
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, b := range Obj.BannerDetails {

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.bannerdetails(bannerid,
									  url,
									  redirecturl,
									  type,
									  movingtext)
									  values($1,$2,$3,$4,$5)RETURNING id`,
			Obj.Id,
			b.URL,
			b.RedirectURL,
			b.Type,
			b.MovingText)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.BannerResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.BannerResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("BannerRepository Update: Query Error", err)
		return &domain.BannerResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.BannerResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Banner details updated successfully",
	}, nil

}

func (myRepo BannerRepository) GetAll(Title string) []domain.BannerPayload {

	defer common.PanicRecovery("BannerRepository", "GetAll")

	myResult := []domain.BannerPayload{}
	conditions := []string{}
	args := []interface{}{}
	i := 1

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("BannerRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("BannerRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
					 title,
					 deleted,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime
					 from commerce.banner WHERE deleted = 0`

	if Title != "" {
		conditions = append(conditions,
			fmt.Sprintf("(upper(title) ILIKE $%d || '%%' )", i),
		)
		args = append(args, strings.ToUpper(Title))
		i++
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	QRows, err := myConn.Query(context.Background(), query, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("BannerRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("BannerRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.BannerPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.Title,
			&myItem.Deleted,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("BannerRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("BannerRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		mDetail := myRepo.GetAllDetailByBannerId(domain.BannerRequest{Id: myItem.Id})
		myItem.BannerDetails = mDetail

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo BannerRepository) Delete(Id string) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerRepository", "Delete")

	myResult := domain.BannerResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository Delete : DB Connection Error")

		return &domain.BannerResponse{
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
			return &domain.BannerResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.BannerResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("BannerRepository Delete : DB Connection Error")
		return &domain.BannerResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.banner SET deleted = 1 
																				 WHERE id = $1`, Id)
	if err != nil {
		tx.Rollback(ctx)
		return &domain.BannerResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete banner",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.BannerResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Banner not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("BannerRepository Delete: Query Error", err)
		return &domain.BannerResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.BannerResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Banner deleted successfully",
	}, nil

}

func (myRepo BannerRepository) GetById(Id string) (*domain.BannerPayload, error) {

	defer common.PanicRecovery("BannerRepository", "GetById")

	var myResult domain.BannerPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository GetById : DB Connection Error")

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
					 title,
					 deleted,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime
					 from commerce.banner WHERE deleted = 0 AND id = $1`, Id).Scan(

		&myResult.Id,
		&myResult.Title,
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

	mDetail := myRepo.GetAllDetailByBannerId(domain.BannerRequest{Id: myResult.Id})
	myResult.BannerDetails = mDetail

	return &myResult, nil

}

func (myRepo BannerRepository) GetAllDetailByBannerId(mReq domain.BannerRequest) []domain.BannerDetails {

	defer common.PanicRecovery("BannerRepository", "GetAllDetailByBannerId")

	myResult := []domain.BannerDetails{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("BannerRepository GetAllDetailByBannerId : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("BannerRepository GetAllDetailByBannerId : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("BannerRepository GetAllDetailByBannerId : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 bannerid,
									  						 url,
									  						 redirecturl,
									  						 type,
									  						 movingtext
					 										 from commerce.bannerdetails where bannerid = $1`, mReq.Id)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("BannerRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("BannerRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.BannerDetails{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.BannerId,
			&myItem.URL,
			&myItem.RedirectURL,
			&myItem.Type,
			&myItem.MovingText)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("BannerRepository GetAllDetailByBannerId : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("BannerRepository GetAllDetailByBannerId : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}
