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

	"github.com/jackc/pgx/v5/pgconn"
)

type IUserRepository interface {
	Create(Obj *domain.UserPayload) (*domain.UserResponse, error)
	GetByEmailName(Req string) (*domain.UserPayload, error)
	UpdateUser(Obj *domain.UserPayload) (*domain.UserResponse, error)
	GetById(Id string) (*domain.UserPayload, error)
	GetAllCustomers(mReq domain.UserRequest) []domain.UserPayload
}

type UserRepository struct{}

func (myRepo UserRepository) Create(Obj *domain.UserPayload) (*domain.UserResponse, error) {

	defer common.PanicRecovery("UserRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository Create : DB Connection Error")

		return &domain.UserResponse{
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
			return &domain.UserResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.UserResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	err = myConn.QueryRow(context.Background(), `INSERT INTO commerce.userinfo(name,
													   email,
													   password,
													   createddate,
													   createdtime,
													   admin)
													   values($1,$2,$3,$4,$5,$6)RETURNING id`,
		Obj.Name,
		Obj.Email,
		Obj.Password,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Admin).Scan(&Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.UserResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {

				msg := pgErr.Message

				if strings.Contains(msg, "unique_email") {
					return &domain.UserResponse{
						Id:      Obj.Id,
						Success: false,
						Code:    409,
						Message: "Email already exists",
					}, nil
				}

				return &domain.UserResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    409,
					Message: "Duplicate value exists",
				}, nil
			}
		}

		return &domain.UserResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.UserResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Created Successfully",
	}, nil
}

func (mRepo UserRepository) GetByEmailName(Req string) (*domain.UserPayload, error) {

	defer common.PanicRecovery("UserRepository", "GetByEmailName")

	var myResult domain.UserPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository GetByEmailName : DB Connection Error")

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
								 email,
								 password,
								 createddate,
								 createdtime,
								 admin
								 FROM commerce.userinfo
								 WHERE upper(email) =$1 OR upper(name) =$1`, strings.ToUpper(Req)).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.Email,
		&myResult.Password,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.Admin)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	return &myResult, nil

}

func (myRepo UserRepository) UpdateUser(Obj *domain.UserPayload) (*domain.UserResponse, error) {

	defer common.PanicRecovery("UserRepository", "UpdateUser")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository Create : DB Connection Error")

		return &domain.UserResponse{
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
			return &domain.UserResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.UserResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	_, err = myConn.Exec(context.Background(), `UPDATE commerce.userinfo SET name = $1,
											  email 			=$2,
											  password 			=$3,
											  modifieddate 		=$4,
											  modifiedtime 		=$5
											  WHERE id			=$6`,
		Obj.Name,
		Obj.Email,
		Obj.Password,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Id)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.UserResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {

				msg := pgErr.Message

				if strings.Contains(msg, "unique_email") {
					return &domain.UserResponse{
						Id:      Obj.Id,
						Success: false,
						Code:    409,
						Message: "Email already exists",
					}, nil
				}

				return &domain.UserResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    409,
					Message: "Duplicate value exists",
				}, nil
			}
		}

		return &domain.UserResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	return &domain.UserResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Updated Successfully",
	}, nil

}

func (mRepo UserRepository) GetById(Id string) (*domain.UserPayload, error) {

	defer common.PanicRecovery("UserRepository", "GetById")

	var myResult domain.UserPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository GetById : DB Connection Error")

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
								 email,
								 password,
								 createddate,
								 createdtime,
								 modifieddate,
								 modifiedtime,
								 token,
								 admin
								 FROM commerce.userinfo
								 WHERE id = $1`, Id).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.Email,
		&myResult.Password,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.ModifiedDate,
		&myResult.ModifiedTime,
		&myResult.Token,
		&myResult.Admin)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	return &myResult, nil

}

func (myRepo UserRepository) GetAllCustomers(mReq domain.UserRequest) []domain.UserPayload {

	defer common.PanicRecovery("UserRepository", "GetAllCustomers")

	myResult := []domain.UserPayload{}
	conditions := []string{}
	args := []interface{}{}
	i := 1

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository GetAllCustomers : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("UserRepository GetAllCustomers : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("UserRepository GetAllCustomers : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
								 name,
								 email,
								 createddate,
								 createdtime,
								 modifieddate,
								 modifiedtime
								 from commerce.userinfo WHERE admin = 0`

	if mReq.Name != "" {
		conditions = append(conditions,
			fmt.Sprintf("(upper(name) ILIKE $%d || '%%' )", i),
		)
		args = append(args, strings.ToUpper(mReq.Name))
		i++
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	QRows, err := myConn.Query(context.Background(), query, args...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("UserRepository GetAllCustomers : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("UserRepository GetAllCustomers : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.UserPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.Name,
			&myItem.Email,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("UserRepository GetAllCustomers : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("UserRepository GetAllCustomers : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}
