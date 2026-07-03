package domain

type CartRes interface {
	Create(CartPayload) (CartResponse, error)
	Update(CartPayload) (CartResponse, error)
	GetAllByUserId(CartRequest) (CartResponse, error)
}

type CartPayload struct {
	Id           string            `json:"id"`
	UserId       string            `json:"userid"`
	CartItem     []CartItemPayload `json:"cartitem"`
	CreatedDate  string            `json:"createddate"`
	CreatedTime  string            `json:"createdtime"`
	ModifiedDate string            `json:"modifieddate,omitempty"`
	ModifiedTime string            `json:"modifiedtime,omitempty"`
}

type CartItemPayload struct {
	Id        string  `json:"id"`
	CartId    string  `json:"cartid"`
	ProductId string  `json:"productid"`
	VariantId string  `json:"variantid"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type CartResponse struct {
	Id      string        `json:"id"`
	Token   string        `json:"token,omitempty"`
	Success bool          `json:"success"`
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    []CartPayload `json:"data,omitempty"`
}

type CartRequest struct {
	Id     string `form:"id" json:"id"`
	UserId string `form:"userid" json:"userid"`
}
