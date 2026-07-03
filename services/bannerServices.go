package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"log"
	"strings"

	repos "commerce-api/repository"
)

type IBannerServices interface {
	Create(Obj *domain.BannerPayload) (*domain.BannerResponse, error)
	Update(Obj *domain.BannerPayload) (*domain.BannerResponse, error)
	GetAll(Title string) []domain.BannerPayload
	Delete(Id string) (*domain.BannerResponse, error)
}

type BannerServices struct {
	BannerRepo repos.IBannerRepository
}

func (myService *BannerServices) Create(Obj *domain.BannerPayload) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerServices", "Create")

	return myService.BannerRepo.Create(Obj)

}

func (myService *BannerServices) Update(Obj *domain.BannerPayload) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerServices", "Update")

	mData, err := myService.BannerRepo.GetById(Obj.Id)

	if err != nil || mData.Id == "" {
		return &domain.BannerResponse{}, errors.New("Banner not found")
	}

	newURLs := make(map[string]bool)

	for _, detail := range Obj.BannerDetails {
		newURLs[detail.URL] = true
	}

	for _, oldDetail := range mData.BannerDetails {

		if !newURLs[oldDetail.URL] {

			publicID := common.ExtractPublicID(oldDetail.URL)
			if publicID == "" {
				continue
			}

			if err := common.DeleteAsset(publicID, strings.ToLower(oldDetail.Type)); err != nil {
				log.Println("Cloudinary delete failed:", err)
			}

		}
	}

	return myService.BannerRepo.Update(Obj)

}

func (myService *BannerServices) GetAll(Title string) []domain.BannerPayload {

	defer common.PanicRecovery("BannerServices", "GetAll")

	return myService.BannerRepo.GetAll(Title)

}

func (myService *BannerServices) Delete(Id string) (*domain.BannerResponse, error) {

	defer common.PanicRecovery("BannerServices", "Delete")

	mData, err := myService.BannerRepo.GetById(Id)

	if err != nil || mData.Id == "" {
		return &domain.BannerResponse{}, errors.New("Banner not found")
	}

	for _, mDetail := range mData.BannerDetails {

		publicID := common.ExtractPublicID(mDetail.URL)

		if publicID != "" {
			err := common.DeleteAsset(publicID, strings.ToLower(mDetail.Type))
			if err != nil {
				log.Println("Cloudinary delete failed:", err)
			}

		}
	}

	return myService.BannerRepo.Delete(Id)

}
