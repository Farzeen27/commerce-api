package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"log"

	repos "commerce-api/repository"
)

type ICategoryServices interface {
	Create(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error)
	Update(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error)
	GetById(Id string) (*domain.CategoryPayload, error)
	GetAll(Name string) []domain.CategoryPayload
	Delete(Id string) (*domain.CategoryResponse, error)
}

type CategoryServices struct {
	CategoryRepo repos.ICategoryRepository
}

func (myService *CategoryServices) Create(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryServices", "Create")

	return myService.CategoryRepo.Create(Obj)

}

func (myService *CategoryServices) Update(Obj *domain.CategoryPayload) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryServices", "Update")

	mData, err := myService.CategoryRepo.GetById(Obj.Id)

	if err != nil || mData.Id == "" {
		return &domain.CategoryResponse{}, errors.New("Category not found")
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

	return myService.CategoryRepo.Update(Obj)

}

func (myService *CategoryServices) GetById(Id string) (*domain.CategoryPayload, error) {

	defer common.PanicRecovery("CategoryServices", "GetById")

	return myService.CategoryRepo.GetById(Id)

}

func (myService *CategoryServices) GetAll(Name string) []domain.CategoryPayload {

	defer common.PanicRecovery("CategoryServices", "GetAll")

	return myService.CategoryRepo.GetAll(Name)

}

func (myService *CategoryServices) Delete(Id string) (*domain.CategoryResponse, error) {

	defer common.PanicRecovery("CategoryServices", "Delete")

	mData, err := myService.CategoryRepo.GetById(Id)

	if err != nil || mData.Id == "" {
		return &domain.CategoryResponse{}, errors.New("Category not found")
	}

	publicID := common.ExtractPublicID(mData.ImageURL)

	if publicID != "" {
		err := common.DeleteAsset(publicID, "image")
		if err != nil {
			log.Println("Cloudinary delete failed:", err)
		}
	}

	return myService.CategoryRepo.Delete(Id)

}
