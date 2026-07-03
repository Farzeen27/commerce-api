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

type ICategoryRepository interface {
	Create(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error)
	Update(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error)
	GetById(Id string) (*domain.CategoryPayload, error)
	GetAll(Name string) []domain.CategoryPayload
	Delete(Id string) (*domain.CategoryResponse, error)
}

type CategoryRepository struct{}

func (myRepo CategoryRepository) Create(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CategoryRepository Create : DB Connection Error")

		return &domain.CategoryResponse{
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
			return &domain.CategoryResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	err = myConn.QueryRow(context.Background(), `INSERT INTO commerce.category(name,
													   imageurl,
													   deleted,
													   sortorder,
													   tagline,
													   createddate,
													   createdtime)
													   values($1,$2,$3,$4,$5,$6,$7)RETURNING id`,
		Obj.Name,
		Obj.ImageURL,
		0,
		Obj.SortOrder,
		Obj.TagLine,
		common.GetCurrentDate(),
		common.GetCurrentTime()).Scan(&Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.CategoryResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.CategoryResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo CategoryRepository) Update(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryRepository", "Update")

	myResult := domain.CategoryResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CategoryRepository Update : DB Connection Error")

		return &domain.CategoryResponse{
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
			return &domain.CategoryResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("CategoryRepository Update : DB Connection Error")
		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.category SET name  			= $1,
																			  imageurl  		= $2,
																			  deleted 			= $3,
																			  sortorder 		= $4,
																			  tagline 			= $5,
																			  modifieddate 		= $6,
																			  modifiedtime  	= $7
																			  WHERE id 		    = $8`,
		Obj.Name,
		Obj.ImageURL,
		Obj.Deleted,
		Obj.SortOrder,
		Obj.TagLine,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update customer",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Category not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("CustomerRepository Update: Query Error", err)
		return &domain.CategoryResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.CategoryResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Category updated successfully",
	}, nil

}

func (mRepo CategoryRepository) GetById(Id string) (*domain.CategoryPayload, error) {

	defer common.PanicRecovery("CategoryRepository", "GetById")

	var myResult domain.CategoryPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CategoryRepository GetById : DB Connection Error")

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
								 sortorder,
								 tagline,
								 createddate,
								 createdtime,
								 modifieddate,
								 modifiedtime
								 FROM commerce.category
								 WHERE id = $1 AND deleted = 0`, Id).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.ImageURL,
		&myResult.Deleted,
		&myResult.SortOrder,
		&myResult.TagLine,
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

func (myRepo CategoryRepository) GetAll(Name string) []domain.CategoryPayload {

	defer common.PanicRecovery("CategoryRepository", "GetAll")

	myResult := []domain.CategoryPayload{}
	conditions := []string{}
	args := []interface{}{}
	i := 1

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CategoryRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CategoryRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("CategoryRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
					 name,
					 imageurl,
					 deleted,
					 sortorder,
					 tagline,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime
					 from commerce.category WHERE deleted = 0`

	if Name != "" {
		conditions = append(conditions,
			fmt.Sprintf("(upper(name) ILIKE $%d || '%%' )", i),
		)
		args = append(args, strings.ToUpper(Name))
		i++
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY sortorder ASC"

	QRows, err := myConn.Query(context.Background(), query, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("CategoryRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("CategoryRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.CategoryPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.Name,
			&myItem.ImageURL,
			&myItem.Deleted,
			&myItem.SortOrder,
			&myItem.TagLine,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("CategoryRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("CategoryRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo CategoryRepository) Delete(Id string) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryRepository", "Delete")

	myResult := domain.CategoryResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("CategoryRepository Delete : DB Connection Error")

		return &domain.CategoryResponse{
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
			return &domain.CategoryResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.CategoryResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("CategoryRepository Delete : DB Connection Error")
		return &domain.CategoryResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.category SET deleted = 1 
																				 WHERE id = $1`, Id)
	if err != nil {
		tx.Rollback(ctx)
		return &domain.CategoryResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete category",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.CategoryResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Category not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("CategoryRepository Delete: Query Error", err)
		return &domain.CategoryResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.CategoryResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Category deleted successfully",
	}, nil

}
