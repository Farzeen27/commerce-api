package domain

type WishlistRes interface {
	Create(WishlistPayload) (WishlistResponse, error)
	GetAllByUserId(WishlistRequest) []WishlistPayload
	Delete(WishlistRequest) (WishlistResponse, error)
}

type WishlistPayload struct {
	Id           string `json:"id"`
	ProductId    string `json:"productid"`
	UserId       string `json:"userid"`
	Deleted      int    `json:"deleted"`
	CreatedDate  string `json:"createddate"`
	CreatedTime  string `json:"createdtime"`
	ModifiedDate string `json:"modifieddate,omitempty"`
	ModifiedTime string `json:"modifiedtime,omitempty"`
}

type WishlistResponse struct {
	Id      string            `json:"id"`
	Token   string            `json:"token,omitempty"`
	Success bool              `json:"success"`
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    []WishlistPayload `json:"data,omitempty"`
}

type WishlistRequest struct {
	Id     string `form:"id" json:"id"`
	UserId string `form:"userid" json:"userid"`
}
