package services

import (
	"commerce-api/common"
	"commerce-api/domain"

	repos "commerce-api/repository"
)

type IAddressServices interface {
	Create(Obj *domain.AddressPayload) (*domain.AddressResponse, error)
	Update(Obj *domain.AddressPayload) (*domain.AddressResponse, error)
	GetAllByUserId(UserId string) []domain.AddressPayload
	Delete(Id string) (*domain.AddressResponse, error)
}

type AddressServices struct {
	AddressRepo repos.IAddressRepository
}

func (myService *AddressServices) Create(Obj *domain.AddressPayload) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressServices", "Create")

	if Obj.Primary == 1 {
		mData, _ := myService.AddressRepo.GetPrimary(Obj.UserId)

		if mData.Id != "" {
			_, err := myService.AddressRepo.UpdatePrimary(0, Obj.UserId)

			if err != nil {
				return &domain.AddressResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    401,
					Message: "Failed to update status",
				}, err
			}
		}
	}

	return myService.AddressRepo.Create(Obj)

}

func (myService *AddressServices) Update(Obj *domain.AddressPayload) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressServices", "Update")

	if Obj.Primary == 1 {

		mAddress, err := myService.AddressRepo.GetbyId(Obj.Id)
		if err != nil {
			return &domain.AddressResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    401,
				Message: "Address not found",
			}, err
		}

		if mAddress.Primary != 1 {

			mData, _ := myService.AddressRepo.GetPrimary(Obj.UserId)

			if mData.Id != "" {
				_, err := myService.AddressRepo.UpdatePrimary(0, Obj.UserId)

				if err != nil {
					return &domain.AddressResponse{
						Id:      Obj.Id,
						Success: false,
						Code:    401,
						Message: "Failed to update status",
					}, err
				}
			}
		}
	}

	return myService.AddressRepo.Update(Obj)

}

func (myService *AddressServices) GetAllByUserId(UserId string) []domain.AddressPayload {

	defer common.PanicRecovery("AddressServices", "GetAllByUserId")

	return myService.AddressRepo.GetAllByUserId(UserId)

}

func (myService *AddressServices) Delete(Id string) (*domain.AddressResponse, error) {

	defer common.PanicRecovery("AddressServices", "Delete")

	return myService.AddressRepo.Delete(Id)

}
