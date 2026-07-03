package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"

	repos "commerce-api/repository"

	"golang.org/x/crypto/bcrypt"
)

type IUserServices interface {
	Register(Obj *domain.UserPayload) (*domain.UserResponse, error)
	Login(Obj *domain.LoginPayload) (*domain.UserResponse, error)
	UpdateUser(Obj *domain.UserPayload) (*domain.UserResponse, error)
	GetById(Id string) (*domain.UserPayload, error)
	GetAllCustomers(mReq domain.UserRequest) []domain.UserPayload
}

type UserServices struct {
	UserRepo repos.IUserRepository
}

func (myService *UserServices) Register(Obj *domain.UserPayload) (*domain.UserResponse, error) {

	defer common.PanicRecovery("UserService", "Register")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(Obj.Password), bcrypt.DefaultCost)
	Obj.Password = string(hashedPassword)

	myData, err := myService.UserRepo.Create(Obj)

	return myData, err
}

func (myService *UserServices) Login(Obj *domain.LoginPayload) (*domain.UserResponse, error) {

	defer common.PanicRecovery("UserService", "Login")

	if Obj.Token == "" && Obj.Password != "" {

		mData, err := myService.UserRepo.GetByEmailName(Obj.UserData)

		if err != nil || (mData.Name == "" || mData.Email == "") {
			return &domain.UserResponse{
				Id:      "",
				Success: false,
				Code:    404,
				Message: "User not found",
			}, errors.New("User not found")
		}

		err = bcrypt.CompareHashAndPassword([]byte(mData.Password), []byte(Obj.Password))

		if err != nil {
			return &domain.UserResponse{
				Id:      "",
				Success: false,
				Code:    401,
				Message: "Invalid password",
			}, errors.New("Invalid password")
		}

		token, _ := common.GenerateToken(mData.Id, mData.Email)

		return &domain.UserResponse{
			Id:      mData.Id,
			Token:   token,
			Success: true,
			Code:    200,
			Message: "Login successful",
		}, nil

	} else {

		fbToken, err := common.VerifyToken(common.FirebaseApp, Obj.Token)
		if err != nil {
			return &domain.UserResponse{
				Success: false,
				Code:    401,
				Message: "Invalid Google token",
			}, errors.New("Invalid Google token")
		}

		email, ok := fbToken.Claims["email"].(string)
		if !ok || email == "" {
			return &domain.UserResponse{
				Success: false,
				Code:    400,
				Message: "Email not found in token",
			}, errors.New("Email not found in token")
		}

		name, _ := fbToken.Claims["name"].(string)

		mData, err := myService.UserRepo.GetByEmailName(email)

		if err != nil || mData.Email == "" {

			newUser := &domain.UserPayload{
				Name:     name,
				Email:    email,
				Password: "",
			}

			mUser, err := myService.UserRepo.Create(newUser)

			if err != nil {
				return &domain.UserResponse{
					Success: false,
					Code:    500,
					Message: "Failed to create user",
				}, err
			}

			mData.Id = mUser.Id
		}

		token, _ := common.GenerateToken(mData.Id, mData.Email)

		return &domain.UserResponse{
			Id:      mData.Id,
			Token:   token,
			Success: true,
			Code:    200,
			Message: "Google login successful",
		}, nil
	}

}

func (myService *UserServices) UpdateUser(Obj *domain.UserPayload) (*domain.UserResponse, error) {

	defer common.PanicRecovery("UserService", "UpdateUser")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(Obj.Password), bcrypt.DefaultCost)
	Obj.Password = string(hashedPassword)

	if myData, err := myService.UserRepo.UpdateUser(Obj); err != nil {
		return myData, err
	} else {

		return myData, nil
	}
}

func (myService *UserServices) GetById(Id string) (*domain.UserPayload, error) {

	defer common.PanicRecovery("UserService", "GetById")

	mData, err := myService.UserRepo.GetById(Id)

	return mData, err
}

func (myService *UserServices) GetAllCustomers(mReq domain.UserRequest) []domain.UserPayload {

	defer common.PanicRecovery("UserService", "GetAllCustomers")

	return myService.UserRepo.GetAllCustomers(mReq)

}
