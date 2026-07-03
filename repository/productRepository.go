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
)

type IProductRepository interface {
	Create(Obj *domain.ProductPayload) (*domain.ProductResponse, error)
	Update(Obj *domain.ProductPayload) (*domain.ProductResponse, error)
	GetProductByBarcode(Barcode string) (*domain.ProductPayload, error)
	Delete(Id string) (*domain.ProductResponse, error)
	GetAll(mReq domain.ProductRequest) []domain.ProductPayload
	GetAllVariantsByProductId(mReq domain.ProductRequest) []domain.Variant
	GetById(Id string) (*domain.ProductPayload, error)
}

type ProductRepository struct{}

func (myRepo ProductRepository) Create(Obj *domain.ProductPayload) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductRepository", "Create")

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository Create : DB Connection Error")

		return &domain.ProductResponse{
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
			return &domain.ProductResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}

	defer myConn.Release()

	tx, err := myConn.Begin(ctx)
	if err != nil {
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Begin Failed",
		}, err
	}

	if Obj.ImageURL == nil {
		Obj.ImageURL = append(Obj.ImageURL, "")
	}

	err = tx.QueryRow(context.Background(), `INSERT INTO commerce.productinfo(name,
													   categoryid,
													   categoryname,
													   baseprice,
													   totalstock,
													   stockstatus,
													   description,
													   sku,
													   barcode,
													   saleprice,
													   costprice,
													   weight,
													   allowbackorders,
													   tags,
													   shippingclass,
													   returnwindow,
													   warrantyperiod,
													   warrantydetails,
													   imageurl,
													   videourl,
													   createddate,
													   createdtime,
													   deleted,
													   stockthreshold,
													   collectionid,
													   collectionname)
													   values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26)RETURNING id`,
		Obj.Name,
		Obj.CategoryId,
		Obj.CategoryName,
		Obj.BasePrice,
		Obj.TotalStock,
		Obj.StockStatus,
		Obj.Description,
		Obj.SKU,
		Obj.Barcode,
		Obj.SalePrice,
		Obj.CostPrice,
		Obj.Weight,
		Obj.AllowBackOrders,
		Obj.Tags,
		Obj.ShippingClass,
		Obj.ReturnWindow,
		Obj.WarrantyPeriod,
		Obj.WarrantyDetails,
		Obj.ImageURL,
		Obj.VideoURL,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		0,
		Obj.StockThreshold,
		Obj.CollectionId,
		Obj.CollectionName).Scan(&Obj.Id)

	if err != nil {

		tx.Rollback(context.Background())

		if errors.Is(err, context.DeadlineExceeded) {
			return &domain.ProductResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, v := range Obj.Variants {

		if v.ImageURL == nil {
			v.ImageURL = append(v.ImageURL, "")
		}

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.variant(productid,
									  sku,
									  variantname,
									  regprice,
									  stock,
									  imageurl,
									  saleprice,
									  costprice,
									  stockthreshold)
									  values($1,$2,$3,$4,$5,$6,$7,$8,$9)RETURNING id`,
			Obj.Id,
			v.SKU,
			v.VariantName,
			v.RegPrice,
			v.Stock,
			v.ImageURL,
			v.SalePrice,
			v.CostPrice,
			v.StockThreshold)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.ProductResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.ProductResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Transaction Commit Failed",
		}, err
	}

	return &domain.ProductResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Create Successfully",
	}, nil
}

func (myRepo ProductRepository) Update(Obj *domain.ProductPayload) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductRepository", "Update")

	myResult := domain.ProductResponse{}

	myResult.Success = false
	myResult.Message = "Update Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository Update : DB Connection Error")

		return &domain.ProductResponse{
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
			return &domain.ProductResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("ProductRepository Update : DB Connection Error")
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	if Obj.ImageURL == nil {
		Obj.ImageURL = append(Obj.ImageURL, "")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.productinfo SET name 				= $1,
													   							categoryid         	= $2,
													   							categoryname        = $3,
													   							baseprice         	= $4,
													   							totalstock          = $5,
													   							stockstatus         = $6,
													   							description         = $7,
													   							sku         		= $8,
													   							barcode         	= $9,
													   							saleprice         	= $10,
													   							costprice         	= $11,
													   							weight         	    = $12,
													   							allowbackorders     = $13,
													   							tags         		= $14,
													   							shippingclass       = $15,
													   							returnwindow        = $16,
													   							warrantyperiod		= $17,
													   							warrantydetails		= $18,
													   							imageurl			= $19,
													   							videourl			= $20,
													   							modifieddate 		= $21,
													   							modifiedtime 		= $22,
																				deleted				= $23,
																				stockthreshold		= $24,
																				collectionid		= $25,
																				collectionname		= $26
																				WHERE id 			= $27`,
		Obj.Name,
		Obj.CategoryId,
		Obj.CategoryName,
		Obj.BasePrice,
		Obj.TotalStock,
		Obj.StockStatus,
		Obj.Description,
		Obj.SKU,
		Obj.Barcode,
		Obj.SalePrice,
		Obj.CostPrice,
		Obj.Weight,
		Obj.AllowBackOrders,
		Obj.Tags,
		Obj.ShippingClass,
		Obj.ReturnWindow,
		Obj.WarrantyPeriod,
		Obj.WarrantyDetails,
		Obj.ImageURL,
		Obj.VideoURL,
		common.GetCurrentDate(),
		common.GetCurrentTime(),
		Obj.Deleted,
		Obj.StockThreshold,
		Obj.CollectionId,
		Obj.CollectionName,
		Obj.Id)

	if err != nil {
		tx.Rollback(ctx)
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to update product",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    400,
			Message: "Product not found",
		}, errors.New("no rows affected")
	}

	_, Err := tx.Exec(context.Background(), `DELETE FROM commerce.variant WHERE productid = $1`, Obj.Id)

	if Err != nil {
		tx.Rollback(context.Background())
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Create Failed",
		}, err
	}

	for _, v := range Obj.Variants {

		if v.ImageURL == nil {
			v.ImageURL = append(v.ImageURL, "")
		}

		_, err = tx.Exec(context.Background(), `
			INSERT INTO commerce.variant(productid,
									  sku,
									  variantname,
									  regprice,
									  stock,
									  imageurl,
									  saleprice,
									  costprice,
									  stockthreshold)
									  values($1,$2,$3,$4,$5,$6,$7,$8,$9)RETURNING id`,
			Obj.Id,
			v.SKU,
			v.VariantName,
			v.RegPrice,
			v.Stock,
			v.ImageURL,
			v.SalePrice,
			v.CostPrice,
			v.StockThreshold,
		)

		if err != nil {

			tx.Rollback(context.Background())

			if errors.Is(err, context.DeadlineExceeded) {
				return &domain.ProductResponse{
					Id:      Obj.Id,
					Success: false,
					Code:    504,
					Message: "Failed to Acquire Connection Timeout",
				}, err
			}

			return &domain.ProductResponse{
				Id:      Obj.Id,
				Success: false,
				Code:    500,
				Message: "Create Failed",
			}, err
		}

	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("ProductRepository Update: Query Error", err)
		return &domain.ProductResponse{
			Id:      Obj.Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.ProductResponse{
		Id:      Obj.Id,
		Success: true,
		Code:    200,
		Message: "Product details updated successfully",
	}, nil

}

func (mRepo ProductRepository) GetProductByBarcode(Barcode string) (*domain.ProductPayload, error) {

	defer common.PanicRecovery("UserRepository", "GetProductByBarcode")

	var myResult domain.ProductPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("UserRepository Create : DB Connection Error")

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
					 categoryid,
					 categoryname,
					 baseprice,
					 totalstock,
					 stockstatus,
					 description,
					 sku,
					 barcode,
					 saleprice,
					 costprice,
					 weight,
					 allowbackorders,
					 tags,
					 shippingclass,
					 returnwindow,
					 warrantyperiod,
					 warrantydetails,
					 imageurl,
					 videourl,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime,
					 deleted,
					 stockthreshold,
					 collectionid,
					 collectionname
					 from commerce.productinfo WHERE deleted = 0 AND barcode = $1`, Barcode).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.CategoryId,
		&myResult.CategoryName,
		&myResult.BasePrice,
		&myResult.TotalStock,
		&myResult.StockStatus,
		&myResult.Description,
		&myResult.SKU,
		&myResult.Barcode,
		&myResult.SalePrice,
		&myResult.CostPrice,
		&myResult.Weight,
		&myResult.AllowBackOrders,
		&myResult.Tags,
		&myResult.ShippingClass,
		&myResult.ReturnWindow,
		&myResult.WarrantyPeriod,
		&myResult.WarrantyDetails,
		&myResult.ImageURL,
		&myResult.VideoURL,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.ModifiedDate,
		&myResult.ModifiedTime,
		&myResult.Deleted,
		&myResult.StockThreshold,
		&myResult.CollectionId,
		&myResult.CollectionName)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	mDetail := mRepo.GetAllVariantsByProductId(domain.ProductRequest{Id: myResult.Id})
	myResult.Variants = mDetail

	return &myResult, nil

}

func (myRepo ProductRepository) Delete(Id string) (*domain.ProductResponse, error) {

	defer common.PanicRecovery("ProductRepository", "Delete")

	myResult := domain.ProductResponse{}

	myResult.Success = false
	myResult.Message = "Delete Failed"

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository Delete : DB Connection Error")

		return &domain.ProductResponse{
			Id:      Id,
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
			return &domain.ProductResponse{
				Id:      Id,
				Success: false,
				Code:    504,
				Message: "Failed to Acquire Connection Timeout",
			}, err
		}

		return &domain.ProductResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to Acquire Connection",
		}, err
	}
	defer myConn.Release()

	tx, err := myDb.Begin(ctx)
	if err != nil {
		log.Println("ProductRepository Delete : DB Connection Error")
		return &domain.ProductResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "DataBase Connection Failed",
		}, errors.New("DataBase Connection Failed")
	}

	txQuery, err := tx.Exec(context.Background(), `UPDATE commerce.productinfo SET deleted = 1
																				 WHERE id = $1`, Id)
	if err != nil {
		tx.Rollback(ctx)
		return &domain.ProductResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to delete product",
		}, err
	}

	if txQuery.RowsAffected() == 0 {
		tx.Rollback(ctx)
		return &domain.ProductResponse{
			Id:      Id,
			Success: false,
			Code:    400,
			Message: "Product not found",
		}, errors.New("no rows affected")
	}

	if err = tx.Commit(context.Background()); err != nil {
		log.Println("ProductRepository Delete: Query Error", err)
		return &domain.ProductResponse{
			Id:      Id,
			Success: false,
			Code:    500,
			Message: "Failed to commit transaction",
		}, err
	}

	return &domain.ProductResponse{
		Id:      Id,
		Success: true,
		Code:    200,
		Message: "Product deleted successfully",
	}, nil

}

func (myRepo ProductRepository) GetAll(mReq domain.ProductRequest) []domain.ProductPayload {

	defer common.PanicRecovery("ProductRepository", "GetAll")

	myResult := []domain.ProductPayload{}
	conditions := []string{}
	args := []interface{}{}
	i := 1

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("ProductRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	query := `SELECT id,
					 name,
					 categoryid,
					 categoryname,
					 baseprice,
					 totalstock,
					 stockstatus,
					 description,
					 sku,
					 barcode,
					 saleprice,
					 costprice,
					 weight,
					 allowbackorders,
					 tags,
					 shippingclass,
					 returnwindow,
					 warrantyperiod,
					 warrantydetails,
					 imageurl,
					 videourl,
					 createddate,
					 createdtime,
					 modifieddate,
					 modifiedtime,
					 deleted,
					 stockthreshold,
					 collectionid,
					 collectionname
					 from commerce.productinfo WHERE deleted = 0`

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
			log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("ProductRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.ProductPayload{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.Name,
			&myItem.CategoryId,
			&myItem.CategoryName,
			&myItem.BasePrice,
			&myItem.TotalStock,
			&myItem.StockStatus,
			&myItem.Description,
			&myItem.SKU,
			&myItem.Barcode,
			&myItem.SalePrice,
			&myItem.CostPrice,
			&myItem.Weight,
			&myItem.AllowBackOrders,
			&myItem.Tags,
			&myItem.ShippingClass,
			&myItem.ReturnWindow,
			&myItem.WarrantyPeriod,
			&myItem.WarrantyDetails,
			&myItem.ImageURL,
			&myItem.VideoURL,
			&myItem.CreatedDate,
			&myItem.CreatedTime,
			&myItem.ModifiedDate,
			&myItem.ModifiedTime,
			&myItem.Deleted,
			&myItem.StockThreshold,
			&myItem.CollectionId,
			&myItem.CollectionName)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("ProductRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		mDetail := myRepo.GetAllVariantsByProductId(domain.ProductRequest{Id: myItem.Id})
		myItem.Variants = mDetail

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo ProductRepository) GetAllVariantsByProductId(mReq domain.ProductRequest) []domain.Variant {

	defer common.PanicRecovery("ProductRepository", "GetAll")

	myResult := []domain.Variant{}

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository GetAll : DB Connection Error")
		return myResult
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20)*time.Second)
	defer cancel()

	myConn, err := myDb.Acquire(ctx)

	if err != nil {

		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		}

		log.Println("ProductRepository GetAll : Failed to Acquire Connection")
		return myResult
	}

	defer myConn.Release()

	QRows, err := myConn.Query(context.Background(), `SELECT id,
					 										 productid,
					 										 sku,
					 										 variantname,
					 										 regprice,
					 										 stock,
					 										 imageurl,
															 saleprice,
															 costprice,
															 stockthreshold
					 										 from commerce.variant where productid = $1`, mReq.Id)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
			return myResult
		} else {
			log.Println("ProductRepository GetAll : Error in Query :", err)
			return myResult
		}
	}

	defer QRows.Close()

	for QRows.Next() {

		myItem := domain.Variant{}

		err := QRows.Scan(
			&myItem.Id,
			&myItem.ProductId,
			&myItem.SKU,
			&myItem.VariantName,
			&myItem.RegPrice,
			&myItem.Stock,
			&myItem.ImageURL,
			&myItem.SalePrice,
			&myItem.CostPrice,
			&myItem.StockThreshold)

		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Println("ProductRepository GetAll : Failed to Acquire Connection Timeout")
				return myResult
			} else {
				log.Println("ProductRepository GetAll : Error in Scan :", err)
				return myResult
			}
		}

		myResult = append(myResult, myItem)
	}

	return myResult

}

func (myRepo ProductRepository) GetById(Id string) (*domain.ProductPayload, error) {

	defer common.PanicRecovery("ProductRepository", "GetById")

	var myResult domain.ProductPayload

	myDb, result := common.GetDBConnection()

	if !result {
		log.Println("ProductRepository GetById : DB Connection Error")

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
					 									categoryid,
					 									categoryname,
					 									baseprice,
					 									totalstock,
					 									stockstatus,
					 									description,
					 									sku,
					 									barcode,
					 									saleprice,
					 									costprice,
					 									weight,
					 									allowbackorders,
					 									tags,
					 									shippingclass,
					 									returnwindow,
					 									warrantyperiod,
					 									warrantydetails,
					 									imageurl,
					 									videourl,
					 									createddate,
					 									createdtime,
					 									modifieddate,
					 									modifiedtime,
					 									deleted,
					 									stockthreshold,
					 									collectionid,
					 									collectionname
					 									from commerce.productinfo WHERE deleted = 0 AND id=$1`, Id).Scan(

		&myResult.Id,
		&myResult.Name,
		&myResult.CategoryId,
		&myResult.CategoryName,
		&myResult.BasePrice,
		&myResult.TotalStock,
		&myResult.StockStatus,
		&myResult.Description,
		&myResult.SKU,
		&myResult.Barcode,
		&myResult.SalePrice,
		&myResult.CostPrice,
		&myResult.Weight,
		&myResult.AllowBackOrders,
		&myResult.Tags,
		&myResult.ShippingClass,
		&myResult.ReturnWindow,
		&myResult.WarrantyPeriod,
		&myResult.WarrantyDetails,
		&myResult.ImageURL,
		&myResult.VideoURL,
		&myResult.CreatedDate,
		&myResult.CreatedTime,
		&myResult.ModifiedDate,
		&myResult.ModifiedTime,
		&myResult.Deleted,
		&myResult.StockThreshold,
		&myResult.CollectionId,
		&myResult.CollectionName)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &myResult, errors.New("Failed to Acquire Connection Timeout")
		} else {
			return &myResult, err
		}
	}

	mDetail := myRepo.GetAllVariantsByProductId(domain.ProductRequest{Id: myResult.Id})
	myResult.Variants = mDetail

	return &myResult, nil

}
