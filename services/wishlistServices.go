package services

import (
	"commerce-api/common"
	"commerce-api/domain"

	repos "commerce-api/repository"
)

type IWishlistServices interface {
	Create(Obj *domain.WishlistPayload) (*domain.WishlistResponse, error)
	GetAllByUserId(UserId string) []domain.WishlistPayload
	Delete(Id string) (*domain.WishlistResponse, error)
}

type WishlistServices struct {
	WishlistRepo repos.IWishlistRepository
}

func (myService *WishlistServices) Create(Obj *domain.WishlistPayload) (*domain.WishlistResponse, error) {

	defer common.PanicRecovery("WishlistServices", "Create")

	return myService.WishlistRepo.Create(Obj)

}

func (myService *WishlistServices) GetAllByUserId(UserId string) []domain.WishlistPayload {

	defer common.PanicRecovery("WishlistServices", "GetAllByUserId")

	return myService.WishlistRepo.GetAllByUserId(UserId)

}

func (myService *WishlistServices) Delete(Id string) (*domain.WishlistResponse, error) {

	defer common.PanicRecovery("WishlistServices", "Delete")

	return myService.WishlistRepo.Delete(Id)

}
