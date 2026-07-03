package domain

type ProductRes interface {
	Register(ProductPayload) (ProductResponse, error)
	Update(ProductPayload) (ProductResponse, error)
	GetProductByBarcode(ProductRequest) (*ProductPayload, error)
	GetAll(ProductRequest) []ProductPayload
	UpdateStock(ProductStockPayload) (ProductResponse, error)
	Delete(ProductRequest) (ProductResponse, error)
}

type ProductPayload struct {
	Id              string    `json:"id"`
	Name            string    `json:"name"`
	CategoryId      string    `json:"categoryid,omitempty"`
	CategoryName    string    `json:"categoryname,omitempty"`
	BasePrice       float64   `json:"baseprice"`
	TotalStock      int       `json:"totalstock"`
	StockStatus     string    `json:"stockstatus"`
	Description     string    `json:"description,omitempty"`
	SKU             string    `json:"sku"`
	Barcode         string    `json:"barcode"`
	SalePrice       float64   `json:"saleprice"`
	CostPrice       float64   `json:"costprice"`
	Weight          float64   `json:"weight,omitempty"`
	AllowBackOrders int       `json:"allowbackorders"`
	Tags            string    `json:"tags,omitempty"`
	ShippingClass   string    `json:"shippingclass,omitempty"`
	ReturnWindow    string    `json:"returnwindow,omitempty"`
	WarrantyPeriod  string    `json:"warrantyperiod,omitempty"`
	WarrantyDetails string    `json:"warrantydetails,omitempty"`
	ImageURL        []string  `json:"imageurl,omitempty"`
	VideoURL        string    `json:"videourl,omitempty"`
	Variants        []Variant `json:"variants,omitempty"`
	StockThreshold  int       `json:"stockthreshold"`
	CollectionId    string    `json:"collectionid,omitempty"`
	CollectionName  string    `json:"collectionname,omitempty"`
	CreatedDate     string    `json:"createddate"`
	CreatedTime     string    `json:"createdtime"`
	ModifiedDate    string    `json:"modifieddate,omitempty"`
	ModifiedTime    string    `json:"modifiedtime,omitempty"`
	Deleted         int       `json:"deleted"`
}

type Variant struct {
	Id             string   `json:"id"`
	ProductId      string   `json:"productid"`
	SKU            string   `json:"sku"`
	VariantName    string   `json:"variantname"`
	RegPrice       float64  `json:"regprice"`
	SalePrice      float64  `json:"saleprice"`
	CostPrice      float64  `json:"costprice"`
	Stock          int      `json:"stock"`
	StockThreshold int      `json:"stockthreshold"`
	ImageURL       []string `json:"imageurl,omitempty"`
}
type ProductRequest struct {
	Id         string `form:"id" json:"id"`
	Name       string `form:"name" json:"name"`
	Barcode    string `form:"barcode" json:"barcode"`
	LowStocks  int    `form:"lowstocks" json:"lowstocks"`
	BusinessId string `form:"businessid" json:"businessid"`
}

type ProductResponse struct {
	Id      string           `json:"id"`
	Token   string           `json:"token,omitempty"`
	Success bool             `json:"success"`
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    []ProductPayload `json:"data,omitempty"`
}

type ProductStockPayload struct {
	Id        string `json:"id"`
	Operation int    `json:"operation" validate:"required,oneof=add subtract"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}
