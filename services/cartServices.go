package services

import (
	"commerce-api/common"
	"commerce-api/domain"

	repos "commerce-api/repository"
)

type ICartServices interface {
	Create(Obj *domain.CartPayload) (*domain.CartResponse, error)
	Update(Obj *domain.CartPayload) (*domain.CartResponse, error)
	Delete(Id string) (*domain.CartResponse, error)
	GetAllByUserId(UserId string) []domain.CartPayload
}

type CartServices struct {
	CartRepo repos.ICartRepository
}

func (myService *CartServices) Create(Obj *domain.CartPayload) (*domain.CartResponse, error) {

	defer common.PanicRecovery("CartServices", "Create")

	return myService.CartRepo.Create(Obj)

}

func (myService *CartServices) Update(Obj *domain.CartPayload) (*domain.CartResponse, error) {

	defer common.PanicRecovery("CartServices", "Update")

	return myService.CartRepo.Update(Obj)

}

func (myService *CartServices) GetAllByUserId(UserId string) []domain.CartPayload {

	defer common.PanicRecovery("CartServices", "GetAllByUserId")

	return myService.CartRepo.GetAllByUserId(UserId)

}
