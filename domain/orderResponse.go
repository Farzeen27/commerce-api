package domain

type OrderRes interface {
	Create(OrderPayload) (OrderResponse, error)
	Update(OrderPayload) (OrderResponse, error)
	GetAllByUserId(OrderRequest) (OrderResponse, error)
	VerifyPayment(VerifyOrderRequest) (OrderResponse, error)
	UpdateStatus(OrderRequest) (OrderResponse, error)
	Cancel(OrderRequest) (OrderResponse, error)
}

type OrderPayload struct {
	Id                string             `json:"id"`
	UserId            string             `json:"userid"`
	UserName          string             `json:"username"`
	Email             string             `json:"email"`
	AddressLine1      string             `json:"addressline1"`
	AddressLine2      string             `json:"addressline2,omitempty"`
	City              string             `json:"city"`
	State             string             `json:"state"`
	PostalCode        string             `json:"postalcode"`
	Country           string             `json:"country"`
	PaymentMethod     string             `json:"paymentmethod"`
	PaymentProvider   string             `json:"paymentprovider"`
	PaymentStatus     string             `json:"paymentstatus"`
	Subtotal          float64            `json:"subtotal"`
	Tax               float64            `json:"tax"`
	Shipping          float64            `json:"shipping"`
	Total             float64            `json:"total"`
	Currency          string             `json:"currency"`
	CartId            string             `json:"cartid"`
	Notes             string             `json:"notes,omitempty"`
	OrderItem         []OrderItemPayload `json:"orderitem"`
	Status            string             `json:"status"`
	PhoneNumber       string             `json:"phonenumber"`
	SecondaryNumber   string             `json:"secondarynumber"`
	RazorpayOrderId   string             `json:"razorpayorderid"`
	RazorpayPaymentId string             `json:"razorpaypaymentid"`
	RazorpaySignature string             `json:"razorpaysignature"`
	CreatedDate       string             `json:"createddate"`
	CreatedTime       string             `json:"createdtime"`
	ModifiedDate      string             `json:"modifieddate"`
	ModifiedTime      string             `json:"modifiedtime"`
	DeliveryStatus    string             `json:"deliverystatus"`
	TrackingNumber    string             `json:"trackingnumber"`
	CourierName       string             `json:"couriername"`
	EstimatedDelivery string             `json:"estimateddelivery"`
	DeliveredDate     string             `json:"delivereddate"`
	DeliveredTime     string             `json:"deliveredtime"`
	RefundId          string             `json:"refundid"`
	RefundAmount      string             `json:"refundamount"`
}

type OrderItemPayload struct {
	Id        string  `json:"id"`
	OrderId   string  `json:"Orderid"`
	ProductId string  `json:"productid"`
	VariantId string  `json:"variantid"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitprice"`
	LineTotal float64 `json:"linetotal"`
}

type OrderResponse struct {
	Id              string         `json:"id"`
	Token           string         `json:"token,omitempty"`
	Success         bool           `json:"success"`
	Code            int            `json:"code"`
	Message         string         `json:"message"`
	RazorpayOrderId string         `json:"razorpayorderid"`
	Data            []OrderPayload `json:"data,omitempty"`
}

type OrderRequest struct {
	Id                string `form:"id" json:"id"`
	UserId            string `form:"userid" json:"userid"`
	DeliveryStatus    string `form:"deliverystatus" json:"deliverystatus"`
	TrackingNumber    string `form:"trackingnumber" json:"trackingnumber"`
	CourierName       string `form:"couriername" json:"couriername"`
	EstimatedDelivery string `form:"estimateddelivery" json:"estimateddelivery"`
}

type VerifyOrderRequest struct {
	Id                string `form:"id" json:"id"`
	RazorpayOrderId   string `form:"razorpayorderid" json:"razorpayorderid"`
	RazorpayPaymentId string `form:"razorpaypaymentid" json:"razorpaypaymentid"`
	RazorpaySignature string `form:"razorpaysignature" json:"razorpaysignature"`
}
