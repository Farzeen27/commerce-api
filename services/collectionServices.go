package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"log"

	repos "commerce-api/repository"
)

type ICollectionServices interface {
	Create(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error)
	Update(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error)
	GetAll() []domain.CollectionPayload
	Delete(Id string) (*domain.CollectionResponse, error)
}

type CollectionServices struct {
	CollectionRepo repos.ICollectionRepository
}

func (myService *CollectionServices) Create(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionServices", "Create")

	return myService.CollectionRepo.Create(Obj)

}

func (myService *CollectionServices) Update(Obj *domain.CollectionPayload) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionServices", "Update")

	mData, err := myService.CollectionRepo.GetById(Obj.Id)

	if err != nil || mData.Id == "" {
		return &domain.CollectionResponse{}, errors.New("Collection not found")
	}

	if mData.ImageURL != Obj.ImageURL || Obj.ImageURL == "" {

		publicID := common.ExtractPublicID(mData.ImageURL)

		if publicID != "" {
			err := common.DeleteAsset(publicID, "image")
			if err != nil {
				log.Println("Cloudinary delete failed:", err)
			}
		}

	}

	return myService.CollectionRepo.Update(Obj)

}

func (myService *CollectionServices) GetAll() []domain.CollectionPayload {

	defer common.PanicRecovery("CollectionServices", "GetAll")

	return myService.CollectionRepo.GetAll()

}

func (myService *CollectionServices) Delete(Id string) (*domain.CollectionResponse, error) {

	defer common.PanicRecovery("CollectionServices", "Delete")

	mData, err := myService.CollectionRepo.GetById(Id)

	if err != nil || mData.Id == "" {
		return &domain.CollectionResponse{}, errors.New("Collection not found")
	}

	publicID := common.ExtractPublicID(mData.ImageURL)

	if publicID != "" {
		err := common.DeleteAsset(publicID, "image")
		if err != nil {
			log.Println("Cloudinary delete failed:", err)
		}
	}

	return myService.CollectionRepo.Delete(Id)

}
