package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"log"
	"strings"

	repos "commerce-api/repository"
)

type IReviewServices interface {
	Create(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error)
	Update(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error)
	GetAll(ProductId string) []domain.ReviewPayload
	Delete(Id string) (*domain.ReviewResponse, error)
}

type ReviewServices struct {
	ReviewRepo repos.IReviewRepository
}

func (myService *ReviewServices) Create(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewServices", "Create")

	return myService.ReviewRepo.Create(Obj)

}

func (myService *ReviewServices) Update(Obj *domain.ReviewPayload) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewServices", "Update")

	mData, err := myService.ReviewRepo.GetById(Obj.Id)

	if err != nil || mData.Id == "" {
		return &domain.ReviewResponse{}, errors.New("Review not found")
	}

	if Obj.ImageURL == nil {
		Obj.ImageURL = []string{}
	}

	newAssets := make(map[string]bool)
	for _, url := range Obj.ImageURL {
		newAssets[url] = true
	}

	for _, oldURL := range mData.ImageURL {
		if !newAssets[oldURL] {
			publicID := common.ExtractPublicID(oldURL)
			if publicID != "" {
				err := common.DeleteAsset(publicID, "image")
				if err != nil {
					log.Println("Cloudinary delete failed:", err)
				}
			}
		}
	}

	return myService.ReviewRepo.Update(Obj)

}

func (myService *ReviewServices) GetAll(ProductId string) []domain.ReviewPayload {

	defer common.PanicRecovery("ReviewServices", "GetAll")

	return myService.ReviewRepo.GetAll(ProductId)

}

func (myService *ReviewServices) Delete(Id string) (*domain.ReviewResponse, error) {

	defer common.PanicRecovery("ReviewServices", "Delete")

	mData, err := myService.ReviewRepo.GetById(Id)

	if err != nil || mData.Id == "" {
		return &domain.ReviewResponse{}, errors.New("Review not found")
	}

	for _, imgURL := range mData.ImageURL {

		publicID := common.ExtractPublicID(imgURL)

		if publicID == "" {
			continue
		}

		resourceType := "image"
		if strings.Contains(imgURL, "/video/") {
			resourceType = "video"
		}

		err := common.DeleteAsset(publicID, resourceType)
		if err != nil {
			log.Println("Cloudinary delete failed:", publicID, err)
		}

	}

	return myService.ReviewRepo.Delete(Id)

}
