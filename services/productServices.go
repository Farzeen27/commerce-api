package services

import (
	"commerce-api/common"
	"commerce-api/domain"
	"errors"
	"log"

	repos "commerce-api/repository"
)

type IProductServices interface {
	Create(Obj *domain.ProductPayload) (*domain.ProductResponse, error)
	Update(Obj *domain.ProductPayload) (*domain.ProductResponse, error)
	GetProductByBarcode(mReq domain.ProductRequest) (*domain.ProductPayload, error)
	Delete(Id string) (*domain.ProductResponse, error)
	GetAll(mReq domain.ProductRequest) []domain.ProductPayload
}

type ProductServices struct {
	ProductRepo repos.IProductRepository
}

func (myService *ProductServices) Create(Obj *domain.ProductPayload) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductServices", "Create")

	return myService.ProductRepo.Create(Obj)

}

func (myService *ProductServices) Update(Obj *domain.ProductPayload) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductServices", "Update")

	mData, err := myService.ProductRepo.GetById(Obj.Id)

	if err != nil || mData.Id == "" {
		return nil, errors.New("product not found")
	}

	newAssets := make(map[string]bool)

	for _, url := range Obj.ImageURL {
		newAssets[url] = true
	}

	// if Obj.VideoURL != "" {
	// 	newAssets[Obj.VideoURL] = true
	// }

	for _, variant := range Obj.Variants {
		for _, url := range variant.ImageURL {
			newAssets[url] = true
		}
	}

	for _, oldURL := range mData.ImageURL {
		if !newAssets[oldURL] {
			common.DeleteAsset(oldURL, "image")
		}
	}

	// if mData.VideoURL != "" &&
	// 	!newAssets[mData.VideoURL] {
	// 	common.DeleteAsset(mData.VideoURL, "video")
	// }

	for _, oldVariant := range mData.Variants {
		for _, oldURL := range oldVariant.ImageURL {
			if !newAssets[oldURL] {
				common.DeleteAsset(oldURL, "image")
			}
		}
	}

	return myService.ProductRepo.Update(Obj)

}

func (myService *ProductServices) GetProductByBarcode(mReq domain.ProductRequest) (*domain.ProductPayload, error) {

	defer common.PanicRecovery("ProductServices", "GetProductByBarcode")

	return myService.ProductRepo.GetProductByBarcode(mReq.Barcode)

}

func (myService *ProductServices) Delete(Id string) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductServices", "Delete")

	mData, err := myService.ProductRepo.GetById(Id)

	if err != nil || mData.Id == "" {
		return &domain.ProductResponse{}, errors.New("Product not found")
	}

	for _, mDetail := range mData.Variants {

		for _, imgURL := range mDetail.ImageURL {

			publicID := common.ExtractPublicID(imgURL)

			if publicID != "" {
				err := common.DeleteAsset(publicID, "image")
				if err != nil {
					log.Println("Cloudinary delete failed:", err)
				}
			}

		}

	}

	return myService.ProductRepo.Delete(Id)

}

func (myService *ProductServices) GetAll(mReq domain.ProductRequest) []domain.ProductPayload {

	defer common.PanicRecovery("ProductServices", "GetAll")

	return myService.ProductRepo.GetAll(mReq)
}
